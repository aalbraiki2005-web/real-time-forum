package handler

import (
	"encoding/json"
	"forum/database"
	"net/http"
	"strconv"
	"strings"
)

func jsonOK(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(data)
}

func jsonErr(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": msg})
}

func WithCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next(w, r)
	}
}

func ApiLoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	usernameLower := strings.ToLower(req.Username)
	userID, err := database.AuthenticateUser(usernameLower, req.Password)
	if err != nil {
		jsonErr(w, http.StatusUnauthorized, "Invalid username or password")
		return
	}

	database.DeleteSessionsByUserID(userID)

	sessionID, err := database.CreateSession(userID)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not create session")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		MaxAge:   3600 * 24,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	username, _ := database.GetUserByID(userID)
	jsonOK(w, map[string]any{"ok": true, "username": username, "user_id": userID})
}

func ApiRegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req struct {
		Username  string `json:"nickname"`
		Age       int    `json:"age"`
		Gender    string `json:"gender"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Email     string `json:"email"`
		Password  string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if len(req.Username) > 30 || len(req.Email) > 254 || len(req.Password) > 64 ||
		len(req.FirstName) > 50 || len(req.LastName) > 50 {
		jsonErr(w, http.StatusBadRequest, "input too long")
		return
	}

	if req.Age < 1 || req.Age > 150 {
		jsonErr(w, http.StatusBadRequest, "Invalid age")
		return
	}
	switch req.Gender {
	case "male", "female":
	default:
		jsonErr(w, http.StatusBadRequest, "Invalid gender")
		return
	}
	if req.FirstName == "" || req.LastName == "" {
		jsonErr(w, http.StatusBadRequest, "First name and last name are required")
		return
	}

	if err := validateEmail(req.Email); err != nil {
		jsonErr(w, http.StatusBadRequest, "Invalid email format")
		return
	}
	if err := validateUsername(req.Username); err != nil {
		jsonErr(w, http.StatusBadRequest, "Invalid username format")
		return
	}
	if err := validatePassword(req.Password, req.Username, req.Email); err != nil {
		jsonErr(w, http.StatusBadRequest, err.Error())
		return
	}

	usernameLower := strings.ToLower(req.Username)
	usernameExists, emailExists, err := database.CheckUserExists(usernameLower, req.Email)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "Something went wrong, please try again")
		return
	}

	switch {
	case usernameExists && emailExists:
		jsonErr(w, http.StatusConflict, "Username and Email already exist")
		return
	case usernameExists:
		jsonErr(w, http.StatusConflict, "Username already exists, please choose another one")
		return
	case emailExists:
		jsonErr(w, http.StatusConflict, "Email already exists, please use another one")
		return
	}

	if err = database.CreateUser(usernameLower, req.Email, req.Password, req.Age, req.Gender, req.FirstName, req.LastName); err != nil {
		jsonErr(w, http.StatusInternalServerError, "Failed to create account, please try again")
		return
	}

	jsonOK(w, map[string]any{"ok": true})
}

func ApiLogoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	clearSession(w, r)
	jsonOK(w, map[string]any{"ok": true})
}

func ApiGuestHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	clearSession(w, r)
	jsonOK(w, map[string]any{"ok": true})
}

func ApiUploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	if _, ok := getSession(r); !ok {
		jsonErr(w, http.StatusUnauthorized, "authentication required")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, MaxImageSize+(1<<20))
	if err := r.ParseMultipartForm(MaxImageSize + (1 << 20)); err != nil {
		jsonErr(w, http.StatusBadRequest, "could not parse multipart form")
		return
	}

	file, _, err := r.FormFile("image")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "no image provided")
		return
	}
	defer file.Close()

	imagePath, err := SaveUploadedImage(file)
	if err != nil {
		switch err {
		case ErrImageTooLarge, ErrUnsupportedImageType:
			jsonErr(w, http.StatusBadRequest, err.Error())
		default:
			jsonErr(w, http.StatusInternalServerError, "image upload failed")
		}
		return
	}

	jsonOK(w, map[string]any{"ok": true, "url": imagePath})
}

func ApiDeletePostHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		jsonErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	sess, ok := getSession(r)
	if !ok {
		jsonErr(w, http.StatusUnauthorized, "authentication required")
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/posts/")
	postID, err := strconv.Atoi(idStr)
	if err != nil || postID <= 0 {
		jsonErr(w, http.StatusBadRequest, "invalid post id")
		return
	}

	if err := database.DeletePost(postID, sess.UserID); err != nil {
		msg := err.Error()
		switch {
		case strings.Contains(msg, "not found"):
			jsonErr(w, http.StatusNotFound, "post not found")
		case strings.Contains(msg, "unauthorized"):
			jsonErr(w, http.StatusForbidden, "you don't own this post")
		default:
			jsonErr(w, http.StatusInternalServerError, "could not delete post")
		}
		return
	}

	broadcast, _ := json.Marshal(map[string]any{"type": "posts.deleted", "post_id": postID})
	hub.broadcastAll(broadcast)

	jsonOK(w, map[string]any{"ok": true})
}
