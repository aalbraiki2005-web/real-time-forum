package handler

import (
	"encoding/json"
	"forum/database"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait  = 10 * time.Second
	pongWait   = 60 * time.Second
	pingPeriod = (pongWait * 9) / 10
	maxMsgSize = 1 << 16
)

type Hub struct {
	mu      sync.RWMutex
	clients map[string]*Client
	all     map[*Client]bool
}

var hub = &Hub{
	clients: make(map[string]*Client),
	all:     make(map[*Client]bool),
}

func (h *Hub) add(c *Client) {
	h.mu.Lock()
	h.all[c] = true
	h.mu.Unlock()
}

func (h *Hub) remove(c *Client) {
	h.mu.Lock()
	delete(h.all, c)
	if c.authed {
		if cur, ok := h.clients[c.username]; ok && cur == c {
			delete(h.clients, c.username)
		}
	}
	h.mu.Unlock()
	h.broadcastOnline()
}

func (h *Hub) authenticate(c *Client, username string, userID int) {
	h.mu.Lock()
	if old, ok := h.clients[username]; ok && old != c {
		old.authed = false
		close(old.send)
	}
	c.username = username
	c.userID = userID
	c.authed = true
	h.clients[username] = c
	h.mu.Unlock()
	h.broadcastOnline()
}

func (h *Hub) deauth(c *Client) {
	h.mu.Lock()
	if c.authed {
		if cur, ok := h.clients[c.username]; ok && cur == c {
			delete(h.clients, c.username)
		}
		
	}
	c.authed = false
	c.username = ""
	c.userID = 0
	h.mu.Unlock()
	h.broadcastOnline()
}

func (h *Hub) onlineUsers() []string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	names := make([]string, 0, len(h.clients))
	for name := range h.clients {
		names = append(names, name)
	}
	return names
}

func (h *Hub) broadcastAll(msg []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.all {
		c.trySend(msg)
	}
}

func (h *Hub) broadcastOnline() {
	online := h.onlineUsers()
	msg, _ := json.Marshal(map[string]any{"type": "users.online", "online": online})
	h.broadcastAll(msg)
}

func (h *Hub) sendTo(username string, msg []byte) bool {
	h.mu.RLock()
	c, ok := h.clients[username]
	h.mu.RUnlock()
	if ok {
		c.trySend(msg)
	}
	return ok
}

func (h *Hub) sendToUser(userID int, msg []byte) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	sent := false
	for c := range h.all {
		if c.authed && c.userID == userID {
			c.trySend(msg)
			sent = true
		}
	}
	return sent
}

type Client struct {
	conn     *websocket.Conn
	send     chan []byte
	username string
	userID   int
	authed   bool

	msgTimes []time.Time
}

const (
	msgRateMax    = 5
	msgRateWindow = 5 * time.Second
)

func (c *Client) allowMessage() bool {
	now := time.Now()
	cutoff := now.Add(-msgRateWindow)
	kept := c.msgTimes[:0]
	for _, t := range c.msgTimes {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	c.msgTimes = kept
	if len(c.msgTimes) >= msgRateMax {
		return false
	}
	c.msgTimes = append(c.msgTimes, now)
	return true
}

func (c *Client) trySend(msg []byte) {
	defer func() { _ = recover() }()
	select {
	case c.send <- msg:
	default:
	}
}

func (c *Client) sendJSON(v any) {
	if b, err := json.Marshal(v); err == nil {
		c.trySend(b)
	}
}

func (c *Client) sendErr(msg string) {
	c.sendJSON(map[string]any{"type": "error", "message": msg})
}

func (c *Client) sendErrCode(code int, msg string) {
	c.sendJSON(map[string]any{"type": "error", "code": code, "message": msg})
}

func (c *Client) sendAuthMe() {
	c.sendJSON(map[string]any{
		"type":     "auth.me",
		"ok":       c.authed,
		"username": c.username,
		"user_id":  c.userID,
	})
}

var upgrader = websocket.Upgrader{
	CheckOrigin:     func(r *http.Request) bool { return true },
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	Error: func(w http.ResponseWriter, r *http.Request, status int, reason error) {
		http.Error(w, "websocket unavailable", http.StatusServiceUnavailable)
	},
}

func WsHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WS upgrade error:", err)
		return
	}

	client := &Client{conn: conn, send: make(chan []byte, 64)}
	hub.add(client)

	if sess, ok := getSession(r); ok {
		if username, err := database.GetUserByID(sess.UserID); err == nil {
			hub.authenticate(client, username, sess.UserID)
		}
	}

	go client.writePump()

	online := hub.onlineUsers()
	client.sendJSON(map[string]any{"type": "users.online", "online": online})

	client.readPump()

	hub.remove(client)
	conn.Close()
}

func (c *Client) readPump() {
	defer c.conn.Close()

	c.conn.SetReadLimit(maxMsgSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, raw, err := c.conn.ReadMessage()
		if err != nil {
			return
		}

		var env struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(raw, &env); err != nil {
			continue
		}

		switch env.Type {
		case "auth.check":
			c.sendAuthMe()
		case "auth.logout":
			hub.deauth(c)
			c.sendAuthMe()
		case "posts.list":
			c.handlePostsList(raw)
		case "posts.create":
			c.handlePostsCreate(raw)
		case "posts.get":
			c.handlePostsGet(raw)
		case "comments.create":
			c.handleCommentsCreate(raw)
		case "comments.like":
			c.handleCommentReact(raw, 1)
		case "comments.dislike":
			c.handleCommentReact(raw, -1)
		case "comments.delete":
			c.handleCommentDelete(raw)
		case "posts.like":
			c.handleReact(raw, 1)
		case "posts.dislike":
			c.handleReact(raw, -1)
		case "categories.list":
			c.handleCategoriesList()
		case "users.list":
			c.handleUsersList()
		case "messages.list":
			c.handleMessagesList(raw)
		case "messages.send":
			c.handleMessagesSend(raw)
		case "messages.read":
			c.handleMessagesRead(raw)
		case "typing":
			c.handleTyping(raw)
		case "profile.get":
			c.handleProfileGet()
		case "profile.posts":
			c.handleProfilePosts()
		case "profile.liked":
			c.handleProfileLiked()
		case "profile.disliked":
			c.handleProfileDisliked()
		case "profile.comments":
			c.handleProfileComments()
		case "notifications.load":
			c.handleNotificationsLoad()
		case "notifications.markread":
			c.handleNotificationsMarkRead()
		default:
			c.sendErr("unknown message type: " + env.Type)
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *Client) handlePostsList(raw []byte) {
	var req struct {
		CategoryID int `json:"category_id"`
	}
	_ = json.Unmarshal(raw, &req)

	var (
		posts []database.Post
		err   error
	)
	if req.CategoryID > 0 {
		posts, err = database.GetPostsByCategory(req.CategoryID)
	} else {
		posts, err = database.GetAllPosts()
	}
	if err != nil {
		c.sendErr("could not fetch posts")
		return
	}
	if posts == nil {
		posts = []database.Post{}
	}
	c.sendJSON(map[string]any{"type": "posts.list", "posts": posts})
}

func (c *Client) handlePostsCreate(raw []byte) {
	if !c.authed {
		c.sendErr("authentication required")
		return
	}

	var req struct {
		Title       string `json:"title"`
		Content     string `json:"content"`
		CategoryIDs []int  `json:"category_ids"`
		ImagePath   string `json:"image_path"`
	}
	if err := json.Unmarshal(raw, &req); err != nil {
		c.sendErr("invalid posts.create payload")
		return
	}

	if trimEmpty(req.Title) || trimEmpty(req.Content) || len(req.CategoryIDs) == 0 {
		c.sendErr("title, content and at least one category are required")
		return
	}
	if len([]rune(req.Title)) > 50 || len([]rune(req.Content)) > 500 {
		c.sendErr("title or content too long")
		return
	}

	categoryIDs := removeDuplicates(req.CategoryIDs)

	postID, err := database.CreatePostReturningID(c.userID, categoryIDs, req.Title, req.Content, req.ImagePath)
	if err != nil {
		c.sendErr("could not create post")
		return
	}

	post, err := database.GetPostByID(postID)
	if err != nil {
		c.sendErr("post created but could not be loaded")
		return
	}

	msg, _ := json.Marshal(map[string]any{"type": "posts.new", "post": post})
	hub.broadcastAll(msg)
}

func (c *Client) handlePostsGet(raw []byte) {
	var req struct {
		PostID int `json:"post_id"`
	}
	if err := json.Unmarshal(raw, &req); err != nil || req.PostID <= 0 {
		c.sendErr("invalid post_id")
		return
	}

	post, err := database.GetPostByID(req.PostID)
	if err != nil {
		c.sendErr("post not found")
		return
	}

	comments, err := database.GetCommentsByPostID(req.PostID)
	if err != nil {
		comments = []database.Comment{}
	}

	var userLiked, userDisliked bool
	if c.authed {
		post.UserLiked, post.UserDisliked = database.GetUserReaction(c.userID, post.ID)
		userLiked, userDisliked = post.UserLiked, post.UserDisliked
		for i := range comments {
			comments[i].UserLiked, comments[i].UserDisliked = database.GetCommentUserReaction(c.userID, comments[i].ID)
		}
	}
	if comments == nil {
		comments = []database.Comment{}
	}

	c.sendJSON(map[string]any{
		"type":          "posts.detail",
		"post":          post,
		"comments":      comments,
		"user_liked":    userLiked,
		"user_disliked": userDisliked,
	})
}

func (c *Client) handleCommentsCreate(raw []byte) {
	if !c.authed {
		c.sendErr("authentication required")
		return
	}

	var req struct {
		PostID  int    `json:"post_id"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal(raw, &req); err != nil {
		c.sendErr("invalid comments.create payload")
		return
	}
	if req.PostID <= 0 {
		c.sendErr("invalid post_id")
		return
	}
	if trimEmpty(req.Content) {
		c.sendErr("content required")
		return
	}
	if len([]rune(req.Content)) > 300 {
		c.sendErr("content too long")
		return
	}

	commentID, err := database.CreateCommentReturningID(req.PostID, c.userID, req.Content)
	if err != nil {
		c.sendErr("could not create comment")
		return
	}

	if ownerID, err := database.GetPostOwnerID(req.PostID); err == nil && ownerID != c.userID {
		database.CreateNotification(ownerID, c.userID, req.PostID, nil, "comment")
		c.notifyOwner(ownerID, map[string]any{
			"kind":       "comment",
			"actor":      c.username,
			"post_id":    req.PostID,
			"post_title": postTitle(req.PostID),
		})
	}

	now := time.Now().Format("2006-01-02 15:04:05")
	comment := database.Comment{
		ID:           commentID,
		PostID:       req.PostID,
		UserID:       c.userID,
		Username:     c.username,
		Content:      req.Content,
		CreatedAt:    now,
		CreatedAtRaw: now,
	}

	msg, _ := json.Marshal(map[string]any{
		"type":    "comments.new",
		"comment": comment,
		"post_id": req.PostID,
	})
	hub.broadcastAll(msg)
}

func (c *Client) handleCommentReact(raw []byte, value int) {
	if !c.authed {
		c.sendErr("authentication required")
		return
	}

	var req struct {
		CommentID int `json:"comment_id"`
	}
	if err := json.Unmarshal(raw, &req); err != nil || req.CommentID <= 0 {
		c.sendErr("invalid comment_id")
		return
	}

	if err := database.ToggleCommentReaction(c.userID, req.CommentID, value); err != nil {
		c.sendErr("could not save reaction")
		return
	}

	comment, err := database.GetCommentByID(req.CommentID)
	if err != nil {
		c.sendErr("could not load reaction counts")
		return
	}

	if comment.UserID != c.userID {
		kind := "comment_like"
		if value == -1 {
			kind = "comment_dislike"
		}
		commentID := comment.ID
		database.CreateNotification(comment.UserID, c.userID, comment.PostID, &commentID, kind)
		c.notifyOwner(comment.UserID, map[string]any{
			"kind":       kind,
			"actor":      c.username,
			"post_id":    comment.PostID,
			"post_title": postTitle(comment.PostID),
			"comment_id": comment.ID,
		})
	}

	msg, _ := json.Marshal(map[string]any{
		"type":          "comments.reacted",
		"comment_id":    comment.ID,
		"post_id":       comment.PostID,
		"like_count":    comment.Likes,
		"dislike_count": comment.Dislikes,
	})
	hub.broadcastAll(msg)
}

func (c *Client) handleCommentDelete(raw []byte) {
	if !c.authed {
		c.sendErr("authentication required")
		return
	}

	var req struct {
		CommentID int `json:"comment_id"`
	}
	if err := json.Unmarshal(raw, &req); err != nil || req.CommentID <= 0 {
		c.sendErr("invalid comment_id")
		return
	}

	comment, err := database.GetCommentByID(req.CommentID)
	if err != nil {
		c.sendErr("comment not found")
		return
	}
	if comment.UserID != c.userID {
		c.sendErr("you don't own this comment")
		return
	}

	if err := database.DeleteComment(req.CommentID, c.userID); err != nil {
		c.sendErr("could not delete comment")
		return
	}

	msg, _ := json.Marshal(map[string]any{
		"type":       "comments.deleted",
		"comment_id": req.CommentID,
		"post_id":    comment.PostID,
	})
	hub.broadcastAll(msg)
}

func (c *Client) handleReact(raw []byte, value int) {
	if !c.authed {
		c.sendErr("authentication required")
		return
	}

	var req struct {
		PostID int `json:"post_id"`
	}
	if err := json.Unmarshal(raw, &req); err != nil || req.PostID <= 0 {
		c.sendErr("invalid post_id")
		return
	}

	if err := database.TogglePostReaction(c.userID, req.PostID, value); err != nil {
		c.sendErr("could not save reaction")
		return
	}

	if ownerID, err := database.GetPostOwnerID(req.PostID); err == nil && ownerID != c.userID {
		nType := "like"
		if value == -1 {
			nType = "dislike"
		}
		database.CreateNotification(ownerID, c.userID, req.PostID, nil, nType)
		c.notifyOwner(ownerID, map[string]any{
			"kind":       nType,
			"actor":      c.username,
			"post_id":    req.PostID,
			"post_title": postTitle(req.PostID),
		})
	}

	post, err := database.GetPostByID(req.PostID)
	if err != nil {
		c.sendErr("could not load reaction counts")
		return
	}

	msg, _ := json.Marshal(map[string]any{
		"type":          "posts.liked",
		"post_id":       req.PostID,
		"like_count":    post.LikeCount,
		"dislike_count": post.DislikeCount,
	})
	hub.broadcastAll(msg)
}

func (c *Client) handleCategoriesList() {
	categories, err := database.GetAllCategories()
	if err != nil {
		c.sendErr("could not fetch categories")
		return
	}
	if categories == nil {
		categories = []database.Category{}
	}
	c.sendJSON(map[string]any{"type": "categories.list", "categories": categories})
}

func (c *Client) handleUsersList() {
	if !c.authed {
		c.sendErr("authentication required")
		return
	}

	users, err := database.GetUsersWithLastMessage(c.userID)
	if err != nil {
		c.sendErr("could not fetch users")
		return
	}

	online := hub.onlineUsers()
	onlineSet := make(map[string]bool, len(online))
	for _, u := range online {
		onlineSet[u] = true
	}

	for i := range users {
		users[i].Online = onlineSet[users[i].Username]
		n, _ := database.UnreadCount(users[i].ID, c.userID)
		users[i].UnreadCount = n
	}

	c.sendJSON(map[string]any{"type": "users.list", "users": users})
}

func (c *Client) handleMessagesList(raw []byte) {
	if !c.authed {
		c.sendErr("authentication required")
		return
	}

	var req struct {
		UserID int `json:"user_id"`
		Limit  int `json:"limit"`
		Offset int `json:"offset"`
	}
	if err := json.Unmarshal(raw, &req); err != nil || req.UserID <= 0 {
		c.sendErr("invalid user_id")
		return
	}

	limit := req.Limit
	if limit <= 0 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}
	offset := req.Offset
	if offset < 0 {
		offset = 0
	}

	msgs, err := database.GetMessages(c.userID, req.UserID, limit, offset)
	if err != nil {
		c.sendErr("could not fetch messages")
		return
	}

	c.sendJSON(map[string]any{"type": "messages.list", "messages": msgs, "user_id": req.UserID})
}

func (c *Client) handleMessagesSend(raw []byte) {
	if !c.authed {
		c.sendErrCode(401, "authentication required")
		return
	}

	if !c.allowMessage() {
		c.sendErrCode(429, "slow down — you're sending messages too fast")
		return
	}

	var req struct {
		To      string `json:"to"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal(raw, &req); err != nil {
		c.sendErrCode(400, "invalid messages.send payload")
		return
	}
	if req.To == "" || trimEmpty(req.Content) {
		c.sendErrCode(400, "message cannot be empty")
		return
	}
	if len([]rune(req.Content)) > 1000 {
		c.sendErrCode(400, "message too long (max 1000 characters)")
		return
	}

	toUserID, err := database.GetUserIDByUsername(req.To)
	if err != nil {
		c.sendErrCode(404, "recipient not found")
		return
	}

	msgID, err := database.SaveMessage(c.userID, toUserID, req.Content)
	if err != nil {
		c.sendErrCode(500, "could not send message")
		return
	}

	database.CreateNotification(toUserID, c.userID, 0, nil, "message")

	now := time.Now().Format("2006-01-02 15:04")
	out, _ := json.Marshal(map[string]any{
		"type":    "message",
		"from":    c.username,
		"content": req.Content,
		"at":      now,
		"id":      msgID,
	})

	hub.sendTo(req.To, out)
	c.trySend(out)
}

func (c *Client) handleMessagesRead(raw []byte) {
	if !c.authed {
		c.sendErr("authentication required")
		return
	}

	var req struct {
		UserID int `json:"user_id"`
	}
	if err := json.Unmarshal(raw, &req); err != nil || req.UserID <= 0 {
		c.sendErr("invalid user_id")
		return
	}

	if err := database.MarkMessagesRead(req.UserID, c.userID); err != nil {
		c.sendErr("could not mark read")
	}
}

func (c *Client) handleTyping(raw []byte) {
	if !c.authed {
		return
	}
	var req struct {
		To string `json:"to"`
	}
	if err := json.Unmarshal(raw, &req); err != nil || req.To == "" {
		return
	}
	out, _ := json.Marshal(map[string]any{"type": "typing", "from": c.username})
	hub.sendTo(req.To, out)
}

func (c *Client) handleProfileGet() {
	if !c.authed {
		c.sendErr("authentication required")
		return
	}
	profile, err := database.GetUserProfile(c.userID)
	if err != nil {
		c.sendErr("could not load profile")
		return
	}
	c.sendJSON(map[string]any{"type": "profile.get", "profile": profile})
}

func (c *Client) handleProfilePosts() {
	if !c.authed {
		c.sendErr("authentication required")
		return
	}
	posts, err := database.GetPostsByUserID(c.userID)
	if err != nil {
		c.sendErr("could not load your posts")
		return
	}
	if posts == nil {
		posts = []database.Post{}
	}
	c.sendJSON(map[string]any{"type": "profile.posts", "posts": posts})
}

func (c *Client) handleProfileLiked() {
	if !c.authed {
		c.sendErr("authentication required")
		return
	}
	posts, err := database.GetLikedPostsByUserID(c.userID)
	if err != nil {
		c.sendErr("could not load liked posts")
		return
	}
	if posts == nil {
		posts = []database.Post{}
	}
	c.sendJSON(map[string]any{"type": "profile.liked", "posts": posts})
}

func (c *Client) handleProfileDisliked() {
	if !c.authed {
		c.sendErr("authentication required")
		return
	}
	posts, err := database.GetDislikedPostsByUserID(c.userID)
	if err != nil {
		c.sendErr("could not load disliked posts")
		return
	}
	if posts == nil {
		posts = []database.Post{}
	}
	c.sendJSON(map[string]any{"type": "profile.disliked", "posts": posts})
}

func (c *Client) handleProfileComments() {
	if !c.authed {
		c.sendErr("authentication required")
		return
	}
	comments, err := database.GetCommentsByUserID(c.userID)
	if err != nil {
		c.sendErr("could not load your comments")
		return
	}
	if comments == nil {
		comments = []database.UserComment{}
	}
	c.sendJSON(map[string]any{"type": "profile.comments", "comments": comments})
}

func (c *Client) notifyOwner(ownerID int, payload map[string]any) {
	payload["type"] = "notification"
	frame, _ := json.Marshal(payload)
	hub.sendToUser(ownerID, frame)
}

func (c *Client) handleNotificationsLoad() {
	if !c.authed {
		c.sendErr("authentication required")
		return
	}

	stored, err := database.GetUnreadNotifications(c.userID)
	if err != nil {
		c.sendErr("could not load notifications")
		return
	}

	items := make([]map[string]any, 0, len(stored))
	for _, n := range stored {
		items = append(items, map[string]any{
			"id":         n.ID,
			"kind":       n.Type,
			"actor":      n.ActorName,
			"post_id":    n.PostID,
			"comment_id": n.CommentID,
			"post_title": n.PostTitle,
			"created_at": n.CreatedAt,
		})
	}

	c.sendJSON(map[string]any{"type": "notifications.load", "notifications": items})
}

func (c *Client) handleNotificationsMarkRead() {
	if !c.authed {
		c.sendErr("authentication required")
		return
	}
	if err := database.MarkAllNotificationsRead(c.userID); err != nil {
		c.sendErr("could not mark notifications read")
		return
	}
}

func postTitle(postID int) string {
	p, err := database.GetPostByID(postID)
	if err != nil {
		return ""
	}
	return p.Title
}

func trimEmpty(s string) bool {
	for _, r := range s {
		if r != ' ' && r != '\t' && r != '\n' && r != '\r' {
			return false
		}
	}
	return true
}
