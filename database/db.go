package database

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

var DB *sql.DB


func InitDB() {
	db, err := sql.Open("sqlite3", "forum.db")
	if err != nil {
		log.Fatal(err)
	}

	if _, err = db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		log.Fatal("Failed to enable foreign keys:", err)
	}

	DB = db
	CreateTables(db)
	insertDefaultCategories(db)
}

func CreateTables(db *sql.DB) {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			username   TEXT NOT NULL UNIQUE,
			email      TEXT NOT NULL UNIQUE,
			password   TEXT NOT NULL DEFAULT '',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS categories (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			name        TEXT NOT NULL UNIQUE CHECK(name IN ('Education','Sports','Religious','Technology','Entertainment','Health','Other')),
			description TEXT,
			created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS posts (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id     INTEGER NOT NULL,
			category_id INTEGER NOT NULL,
			title       TEXT NOT NULL,
			content     TEXT NOT NULL,
			created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id)     REFERENCES users(id)      ON DELETE CASCADE,
			FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE CASCADE
		);`,
		`CREATE TABLE IF NOT EXISTS post_categories (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			post_id     INTEGER NOT NULL,
			category_id INTEGER NOT NULL,
			created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (post_id)     REFERENCES posts(id)      ON DELETE CASCADE,
			FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE CASCADE,
			UNIQUE(post_id, category_id)
		);`,
		`CREATE TABLE IF NOT EXISTS comments (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			post_id    INTEGER NOT NULL,
			user_id    INTEGER NOT NULL,
			content    TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (post_id) REFERENCES posts(id)  ON DELETE CASCADE,
			FOREIGN KEY (user_id) REFERENCES users(id)  ON DELETE CASCADE
		);`,
		`CREATE TABLE IF NOT EXISTS post_reactions (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id    INTEGER NOT NULL,
			post_id    INTEGER NOT NULL,
			value      INTEGER NOT NULL CHECK(value IN (1, -1)),
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
			FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
			UNIQUE(user_id, post_id)
		);`,
		`CREATE TABLE IF NOT EXISTS comment_reactions (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id    INTEGER NOT NULL,
			comment_id INTEGER NOT NULL,
			value      INTEGER NOT NULL CHECK(value IN (1, -1)),
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id)    REFERENCES users(id)    ON DELETE CASCADE,
			FOREIGN KEY (comment_id) REFERENCES comments(id) ON DELETE CASCADE,
			UNIQUE(user_id, comment_id)
		);`,
		`CREATE TABLE IF NOT EXISTS sessions (
			id         TEXT PRIMARY KEY,
			user_id    INTEGER NOT NULL,
			expires_at DATETIME NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		);`,
		`CREATE TABLE IF NOT EXISTS oauth_accounts (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id     INTEGER NOT NULL,
			provider    TEXT NOT NULL,
			provider_id TEXT NOT NULL,
			created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
			UNIQUE(provider, provider_id)
		);`,
		`CREATE TABLE IF NOT EXISTS notifications (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id    INTEGER NOT NULL,
			actor_id   INTEGER NOT NULL,
			post_id    INTEGER,
			comment_id INTEGER,
			type       TEXT NOT NULL CHECK(type IN ('like','dislike','comment','comment_like','comment_dislike','message')),
			is_read    INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id)  REFERENCES users(id)    ON DELETE CASCADE,
			FOREIGN KEY (actor_id) REFERENCES users(id)    ON DELETE CASCADE,
			FOREIGN KEY (post_id)  REFERENCES posts(id)    ON DELETE CASCADE,
			FOREIGN KEY (comment_id) REFERENCES comments(id) ON DELETE SET NULL
		);`,
		`CREATE INDEX IF NOT EXISTS idx_notifications_user ON notifications(user_id, is_read);`,
		`CREATE INDEX IF NOT EXISTS idx_notifications_unique ON notifications(user_id, actor_id, post_id, type);`,
		`CREATE INDEX IF NOT EXISTS idx_posts_user              ON posts(user_id);`,
		`CREATE INDEX IF NOT EXISTS idx_posts_category          ON posts(category_id);`,
		`CREATE INDEX IF NOT EXISTS idx_post_categories_post    ON post_categories(post_id);`,
		`CREATE INDEX IF NOT EXISTS idx_post_categories_cat     ON post_categories(category_id);`,
		`CREATE INDEX IF NOT EXISTS idx_comments_post           ON comments(post_id);`,
		`CREATE INDEX IF NOT EXISTS idx_comments_user           ON comments(user_id);`,
		`CREATE INDEX IF NOT EXISTS idx_post_reactions_post     ON post_reactions(post_id);`,
		`CREATE INDEX IF NOT EXISTS idx_comment_reactions       ON comment_reactions(comment_id);`,
		`CREATE INDEX IF NOT EXISTS idx_sessions_user           ON sessions(user_id);`,
		`CREATE INDEX IF NOT EXISTS idx_sessions_expires        ON sessions(expires_at);`,
		`CREATE TABLE IF NOT EXISTS messages (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			sender_id   INTEGER NOT NULL,
			receiver_id INTEGER NOT NULL,
			content     TEXT    NOT NULL,
			is_read     INTEGER NOT NULL DEFAULT 0,
			created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (sender_id)   REFERENCES users(id) ON DELETE CASCADE,
			FOREIGN KEY (receiver_id) REFERENCES users(id) ON DELETE CASCADE
		);`,
		`CREATE INDEX IF NOT EXISTS idx_messages_pair ON messages(sender_id, receiver_id, created_at);`,
		`CREATE TRIGGER IF NOT EXISTS update_post_timestamp
		AFTER UPDATE ON posts
		BEGIN
			UPDATE posts SET updated_at = CURRENT_TIMESTAMP WHERE id = NEW.id;
		END;`,
		`CREATE TRIGGER IF NOT EXISTS update_comment_timestamp
		AFTER UPDATE ON comments
		BEGIN
			UPDATE comments SET updated_at = CURRENT_TIMESTAMP WHERE id = NEW.id;
		END;`,
	}

	for _, stmt := range statements {
		if _, err := db.Exec(stmt); err != nil {
			log.Fatal(err)
		}
	}

	if _, err := db.Exec(`ALTER TABLE posts ADD COLUMN image_path TEXT NOT NULL DEFAULT ''`); err != nil {
		_ = err
	}

	userColumnMigrations := []string{
		`ALTER TABLE users ADD COLUMN age INTEGER DEFAULT 0`,
		`ALTER TABLE users ADD COLUMN gender TEXT DEFAULT ''`,
		`ALTER TABLE users ADD COLUMN first_name TEXT DEFAULT ''`,
		`ALTER TABLE users ADD COLUMN last_name TEXT DEFAULT ''`,
	}
	for _, stmt := range userColumnMigrations {
		if _, err := db.Exec(stmt); err != nil {
			_ = err
		}
	}

	migrateNotificationsSchema(db)
}

func migrateNotificationsSchema(db *sql.DB) {
	var ddl string
	err := db.QueryRow(
		`SELECT sql FROM sqlite_master WHERE type='table' AND name='notifications'`,
	).Scan(&ddl)
	if err != nil || strings.Contains(ddl, "comment_like") {
		return
	}

	_, _ = db.Exec(`PRAGMA foreign_keys = OFF`)
	steps := []string{
		`CREATE TABLE notifications_new (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id    INTEGER NOT NULL,
			actor_id   INTEGER NOT NULL,
			post_id    INTEGER,
			comment_id INTEGER,
			type       TEXT NOT NULL CHECK(type IN ('like','dislike','comment','comment_like','comment_dislike','message')),
			is_read    INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id)  REFERENCES users(id)    ON DELETE CASCADE,
			FOREIGN KEY (actor_id) REFERENCES users(id)    ON DELETE CASCADE,
			FOREIGN KEY (post_id)  REFERENCES posts(id)    ON DELETE CASCADE,
			FOREIGN KEY (comment_id) REFERENCES comments(id) ON DELETE SET NULL
		)`,
		`INSERT INTO notifications_new (id, user_id, actor_id, post_id, comment_id, type, is_read, created_at)
		 SELECT id, user_id, actor_id, post_id, comment_id, type, is_read, created_at FROM notifications`,
		`DROP TABLE notifications`,
		`ALTER TABLE notifications_new RENAME TO notifications`,
		`CREATE INDEX IF NOT EXISTS idx_notifications_user ON notifications(user_id, is_read)`,
		`CREATE INDEX IF NOT EXISTS idx_notifications_unique ON notifications(user_id, actor_id, post_id, type)`,
	}
	for _, stmt := range steps {
		if _, err := db.Exec(stmt); err != nil {
			log.Fatal("notifications schema migration failed: ", err)
		}
	}
	_, _ = db.Exec(`PRAGMA foreign_keys = ON`)
}

func insertDefaultCategories(db *sql.DB) {
	_, err := db.Exec(`
		INSERT OR IGNORE INTO categories (name, description) VALUES
		('Education',     'Educational and academic topics'),
		('Sports',        'Sports news and discussions'),
		('Religious',     'Religious and Islamic topics'),
		('Technology',    'Everything related to technology and programming'),
		('Entertainment', 'Movies, music, games, and entertainment'),
		('Health',        'Health, fitness, and wellness topics'),
		('Other',         'General and miscellaneous topics');
	`)
	if err != nil {
		log.Fatal(err)
	}
}

type Session struct {
	ID     string
	UserID int
}

func generateSessionID() (string, error) {
	return uuid.NewString(), nil
}

func CreateSession(userID int) (string, error) {
	sessionID, err := generateSessionID()
	if err != nil {
		return "", err
	}
	expiresAt := time.Now().Add(24 * time.Hour)
	_, err = DB.Exec(`INSERT INTO sessions (id, user_id, expires_at) VALUES (?, ?, ?)`,
		sessionID, userID, expiresAt)
	if err != nil {
		return "", err
	}
	return sessionID, nil
}

func GetSession(sessionID string) (Session, error) {
	var s Session
	err := DB.QueryRow(
		`SELECT id, user_id FROM sessions WHERE id = ? AND expires_at > ?`,
		sessionID, time.Now(),
	).Scan(&s.ID, &s.UserID)
	if err != nil {
		return Session{}, err
	}
	return s, nil
}
func DeleteSession(sessionID string) error {
	_, err := DB.Exec(`DELETE FROM sessions WHERE id = ?`, sessionID)
	return err
}

func DeleteSessionsByUserID(userID int) error {
	_, err := DB.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID)
	return err
}

func CleanExpiredSessions() error {
	_, err := DB.Exec(`DELETE FROM sessions WHERE expires_at <= ?`, time.Now())
	return err
}

func AuthenticateUser(usernameOrEmail, password string) (int, error) {
	var userID int
	var hashedPassword string
	err := DB.QueryRow(
		`SELECT id, password FROM users WHERE username = ? OR email = ?`,
		usernameOrEmail, usernameOrEmail,
	).Scan(&userID, &hashedPassword)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, errors.New("invalid username or password")
		}
		return 0, err
	}
	if err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password)); err != nil {
		return 0, errors.New("invalid username or password")
	}
	return userID, nil
}

func CheckUserExists(username, email string) (usernameExists, emailExists bool, err error) {
	var count int
	if err = DB.QueryRow(`SELECT COUNT(*) FROM users WHERE username = ?`, username).Scan(&count); err != nil {
		return
	}
	usernameExists = count > 0

	if err = DB.QueryRow(`SELECT COUNT(*) FROM users WHERE email = ?`, email).Scan(&count); err != nil {
		return
	}
	emailExists = count > 0
	return
}

func CreateUser(username, email, password string, age int, gender, firstName, lastName string) error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = DB.Exec(
		`INSERT INTO users (username, email, password, age, gender, first_name, last_name) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		username, email, string(hashed), age, gender, firstName, lastName)
	return err
}

func GetUserByID(userID int) (string, error) {
	var username string
	err := DB.QueryRow(`SELECT username FROM users WHERE id = ?`, userID).Scan(&username)
	return username, err
}

type UserProfile struct {
	ID        int
	Username  string
	Email     string
	Age       int
	Gender    string
	FirstName string
	LastName  string
}

func GetUserProfile(userID int) (UserProfile, error) {
	var p UserProfile
	err := DB.QueryRow(`
		SELECT id, username, email,
		       COALESCE(age, 0), COALESCE(gender, ''),
		       COALESCE(first_name, ''), COALESCE(last_name, '')
		FROM users WHERE id = ?`, userID,
	).Scan(&p.ID, &p.Username, &p.Email, &p.Age, &p.Gender, &p.FirstName, &p.LastName)
	return p, err
}


type Post struct {
	ID           int
	UserID       int
	Username     string
	CategoryID   int
	CategoryName string
	Categories   []string
	Title        string
	Content      string
	ImagePath    string
	CreatedAt    string
	CreatedAtRaw string
	LikeCount    int
	DislikeCount int
	CommentCount int
	UserLiked    bool
	UserDisliked bool
}

const basePostQuery = `
	SELECT
		p.id,
		p.user_id,
		u.username,
		p.category_id,
		c.name,
		p.title,
		p.content,
		COALESCE(p.image_path, ''),
		p.created_at,
		COALESCE((SELECT COUNT(*) FROM post_reactions WHERE post_id = p.id AND value =  1), 0),
		COALESCE((SELECT COUNT(*) FROM post_reactions WHERE post_id = p.id AND value = -1), 0),
		COALESCE((SELECT COUNT(*) FROM comments       WHERE post_id = p.id), 0)
	FROM posts p
	LEFT JOIN users      u ON p.user_id     = u.id
	LEFT JOIN categories c ON p.category_id = c.id
`

func scanPost(row interface{ Scan(...interface{}) error }) (Post, error) {
	var post Post
	var username, categoryName, imagePath sql.NullString
	err := row.Scan(
		&post.ID, &post.UserID, &username,
		&post.CategoryID, &categoryName,
		&post.Title, &post.Content, &imagePath, &post.CreatedAt,
		&post.LikeCount, &post.DislikeCount, &post.CommentCount,
	)
	post.Username = username.String
	post.CategoryName = categoryName.String
	post.ImagePath = imagePath.String
	post.CreatedAtRaw = post.CreatedAt
	return post, err
}

func scanPosts(rows *sql.Rows) ([]Post, error) {
	defer rows.Close()
	var posts []Post
	for rows.Next() {
		post, err := scanPost(rows)
		if err != nil {
			return nil, err
		}
		post.CreatedAt = FormatRelativeTime(post.CreatedAt)
		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(posts) == 0 {
		return posts, nil
	}

	ids := make([]interface{}, len(posts))
	indexByID := make(map[int]int, len(posts))
	for i, p := range posts {
		ids[i] = p.ID
		indexByID[p.ID] = i
	}

	placeholders := strings.Repeat("?,", len(ids))
	placeholders = placeholders[:len(placeholders)-1]
	catRows, err := DB.Query(
		`SELECT pc.post_id, c.name
		 FROM post_categories pc
		 INNER JOIN categories c ON pc.category_id = c.id
		 WHERE pc.post_id IN (`+placeholders+`)
		 ORDER BY c.name`,
		ids...,
	)
	if err != nil {
		for i := range posts {
			posts[i].Categories = []string{posts[i].CategoryName}
		}
		return posts, nil
	}
	defer catRows.Close()
	for catRows.Next() {
		var postID int
		var catName string
		if err := catRows.Scan(&postID, &catName); err != nil {
			continue
		}
		if idx, ok := indexByID[postID]; ok {
			posts[idx].Categories = append(posts[idx].Categories, catName)
		}
	}
	for i := range posts {
		if len(posts[i].Categories) == 0 {
			posts[i].Categories = []string{posts[i].CategoryName}
		}
	}
	return posts, nil
}

func GetPostByID(postID int) (Post, error) {
	post, err := scanPost(DB.QueryRow(basePostQuery+` WHERE p.id = ?`, postID))
	if err != nil {
		return Post{}, err
	}
	post.Categories, err = GetCategoriesForPost(post.ID)
	if err != nil {
		post.Categories = []string{post.CategoryName}
	}
	post.CreatedAt = FormatRelativeTime(post.CreatedAt)
	return post, nil
}

func GetAllPosts() ([]Post, error) {
	rows, err := DB.Query(basePostQuery + ` ORDER BY p.created_at DESC`)
	if err != nil {
		return nil, err
	}
	return scanPosts(rows)
}

func GetPostsByCategory(categoryID int) ([]Post, error) {
	rows, err := DB.Query(basePostQuery+`
		INNER JOIN post_categories pc ON p.id = pc.post_id
		WHERE pc.category_id = ?
		GROUP BY p.id
		ORDER BY p.created_at DESC
	`, categoryID)
	if err != nil {
		return nil, err
	}
	return scanPosts(rows)
}

func GetPostsByUserID(userID int) ([]Post, error) {
	rows, err := DB.Query(basePostQuery+` WHERE p.user_id = ? ORDER BY p.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	return scanPosts(rows)
}

func GetLikedPostsByUserID(userID int) ([]Post, error) {
	rows, err := DB.Query(basePostQuery+`
		INNER JOIN post_reactions pr ON p.id = pr.post_id
		WHERE pr.user_id = ? AND pr.value = 1
		ORDER BY pr.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	return scanPosts(rows)
}

func GetCategoriesForPost(postID int) ([]string, error) {
	rows, err := DB.Query(`
		SELECT c.name
		FROM post_categories pc
		INNER JOIN categories c ON pc.category_id = c.id
		WHERE pc.post_id = ?
		ORDER BY c.name
	`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []string
	for rows.Next() {
		var name string
		if err = rows.Scan(&name); err != nil {
			return nil, err
		}
		categories = append(categories, name)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return categories, nil
}

func CreatePostReturningID(userID int, categoryIDs []int, title, content, imagePath string) (int, error) {
	tx, err := DB.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	result, err := tx.Exec(
		`INSERT INTO posts (user_id, category_id, title, content, image_path) VALUES (?, ?, ?, ?, ?)`,
		userID, categoryIDs[0], title, content, imagePath,
	)
	if err != nil {
		return 0, err
	}

	postID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	for _, categoryID := range categoryIDs {
		if _, err = tx.Exec(
			`INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)`,
			postID, categoryID,
		); err != nil {
			return 0, err
		}
	}
	if err = tx.Commit(); err != nil {
		return 0, err
	}
	return int(postID), nil
}

func DeletePost(postID, userID int) error {
	var postUserID int
	err := DB.QueryRow(`SELECT user_id FROM posts WHERE id = ?`, postID).Scan(&postUserID)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("post not found")
		}
		return err
	}
	if postUserID != userID {
		return fmt.Errorf("unauthorized: you don't own this post")
	}

	_, err = DB.Exec(`DELETE FROM posts WHERE id = ?`, postID)
	return err
}


type Category struct {
	ID          int
	Name        string
	Description string
}

func GetAllCategories() ([]Category, error) {
	rows, err := DB.Query(`SELECT id, name, description FROM categories ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []Category
	for rows.Next() {
		var c Category
		if err = rows.Scan(&c.ID, &c.Name, &c.Description); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return categories, nil
}


type Comment struct {
	ID           int
	PostID       int
	UserID       int
	Username     string
	Content      string
	CreatedAt    string
	CreatedAtRaw string
	Likes        int
	Dislikes     int
	UserLiked    bool
	UserDisliked bool
}

type PostWithComments struct {
	Post     Post
	Comments []Comment
}

func CreateCommentReturningID(postID, userID int, content string) (int, error) {
	result, err := DB.Exec(`INSERT INTO comments (post_id, user_id, content) VALUES (?, ?, ?)`,
		postID, userID, content)
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

func GetCommentsByPostID(postID int) ([]Comment, error) {
	rows, err := DB.Query(`
		SELECT c.id, c.post_id, c.user_id, u.username, c.content, c.created_at,
		       COALESCE(SUM(CASE WHEN cr.value = 1  THEN 1 ELSE 0 END), 0) AS likes,
		       COALESCE(SUM(CASE WHEN cr.value = -1 THEN 1 ELSE 0 END), 0) AS dislikes
		FROM comments c
		INNER JOIN users u ON c.user_id = u.id
		LEFT JOIN comment_reactions cr ON cr.comment_id = c.id
		WHERE c.post_id = ?
		GROUP BY c.id
		ORDER BY c.created_at ASC
	`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []Comment
	for rows.Next() {
		var c Comment
		if err = rows.Scan(&c.ID, &c.PostID, &c.UserID, &c.Username, &c.Content, &c.CreatedAt, &c.Likes, &c.Dislikes); err != nil {
			return nil, err
		}
		c.CreatedAtRaw = c.CreatedAt
		c.CreatedAt = FormatRelativeTime(c.CreatedAt)
		comments = append(comments, c)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return comments, nil
}

func DeleteComment(commentID, userID int) error {
	var commentUserID int
	err := DB.QueryRow(`SELECT user_id FROM comments WHERE id = ?`, commentID).Scan(&commentUserID)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("comment not found")
		}
		return err
	}
	if commentUserID != userID {
		return fmt.Errorf("unauthorized: you don't own this comment")
	}

	_, err = DB.Exec(`DELETE FROM comments WHERE id = ?`, commentID)
	return err
}

func GetCommentByID(commentID int) (Comment, error) {
	var c Comment
	err := DB.QueryRow(`
		SELECT c.id, c.post_id, c.user_id, u.username, c.content, c.created_at,
		       COALESCE(SUM(CASE WHEN cr.value = 1  THEN 1 ELSE 0 END), 0) AS likes,
		       COALESCE(SUM(CASE WHEN cr.value = -1 THEN 1 ELSE 0 END), 0) AS dislikes
		FROM comments c
		INNER JOIN users u ON c.user_id = u.id
		LEFT JOIN comment_reactions cr ON cr.comment_id = c.id
		WHERE c.id = ?
		GROUP BY c.id
	`, commentID).Scan(&c.ID, &c.PostID, &c.UserID, &c.Username, &c.Content, &c.CreatedAt, &c.Likes, &c.Dislikes)
	if err != nil {
		return Comment{}, err
	}
	return c, nil
}


func TogglePostReaction(userID, postID, value int) error {
	var existing int
	err := DB.QueryRow(
		`SELECT value FROM post_reactions WHERE user_id = ? AND post_id = ?`,
		userID, postID,
	).Scan(&existing)

	switch {
	case err == sql.ErrNoRows:
		_, err = DB.Exec(`INSERT INTO post_reactions (user_id, post_id, value) VALUES (?, ?, ?)`,
			userID, postID, value)
	case err != nil:
		return err
	case existing == value:
		_, err = DB.Exec(`DELETE FROM post_reactions WHERE user_id = ? AND post_id = ?`, userID, postID)
	default:
		_, err = DB.Exec(`UPDATE post_reactions SET value = ? WHERE user_id = ? AND post_id = ?`,
			value, userID, postID)
	}
	return err
}

func GetUserReaction(userID, postID int) (liked, disliked bool) {
	var value int
	if err := DB.QueryRow(
		`SELECT value FROM post_reactions WHERE user_id = ? AND post_id = ?`,
		userID, postID,
	).Scan(&value); err != nil {
		return false, false
	}
	return value == 1, value == -1
}

func ToggleCommentReaction(userID, commentID, value int) error {
	var existing int
	err := DB.QueryRow(
		`SELECT value FROM comment_reactions WHERE user_id = ? AND comment_id = ?`,
		userID, commentID,
	).Scan(&existing)

	switch {
	case err == sql.ErrNoRows:
		_, err = DB.Exec(`INSERT INTO comment_reactions (user_id, comment_id, value) VALUES (?, ?, ?)`,
			userID, commentID, value)
	case err != nil:
		return err
	case existing == value:
		_, err = DB.Exec(`DELETE FROM comment_reactions WHERE user_id = ? AND comment_id = ?`, userID, commentID)
	default:
		_, err = DB.Exec(`UPDATE comment_reactions SET value = ? WHERE user_id = ? AND comment_id = ?`,
			value, userID, commentID)
	}
	return err
}

func GetCommentUserReaction(userID, commentID int) (liked, disliked bool) {
	var value int
	if err := DB.QueryRow(
		`SELECT value FROM comment_reactions WHERE user_id = ? AND comment_id = ?`,
		userID, commentID,
	).Scan(&value); err != nil {
		return false, false
	}
	return value == 1, value == -1
}


func FormatRelativeTime(timestamp string) string {
	t, err := time.Parse(time.RFC3339, timestamp)
	if err != nil {
		t, err = time.Parse("2006-01-02 15:04:05", timestamp)
		if err != nil {
			return timestamp
		}
	}

	diff := time.Since(t)

	switch {
	case diff < time.Minute:
		return "just now"
	case diff < time.Hour:
		return fmt.Sprintf("%dm", int(diff.Minutes()))
	case diff < 24*time.Hour:
		return fmt.Sprintf("%dh", int(diff.Hours()))
	case diff < 7*24*time.Hour:
		return fmt.Sprintf("%dd", int(diff.Hours()/24))
	case diff < 30*24*time.Hour:
		return fmt.Sprintf("%dw", int(diff.Hours()/(24*7)))
	}

	if t.Year() == time.Now().Year() {
		return t.Format("Jan 2")
	}
	return t.Format("Jan 2, 2006")
}

func GetUserByProviderID(provider, providerID string) (int, error) {
	var userID int
	err := DB.QueryRow(
		`SELECT user_id FROM oauth_accounts WHERE provider = ? AND provider_id = ?`,
		provider, providerID,
	).Scan(&userID)
	return userID, err
}

func GetUserIDByEmail(email string) (int, error) {
	var userID int
	err := DB.QueryRow(
		`SELECT id FROM users WHERE email = ?`, email,
	).Scan(&userID)
	return userID, err
}

func LinkOAuthProvider(userID int, provider, providerID string) error {
	_, err := DB.Exec(
		`INSERT OR IGNORE INTO oauth_accounts (user_id, provider, provider_id) VALUES (?, ?, ?)`,
		userID, provider, providerID,
	)
	return err
}

func CreateOAuthUser(username, email, provider, providerID string) (int, error) {
	tx, err := DB.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	result, err := tx.Exec(
		`INSERT INTO users (username, email, password) VALUES (?, ?, '')`,
		username, email,
	)
	if err != nil {
		return 0, err
	}

	userID64, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	userID := int(userID64)

	_, err = tx.Exec(
		`INSERT INTO oauth_accounts (user_id, provider, provider_id) VALUES (?, ?, ?)`,
		userID, provider, providerID,
	)
	if err != nil {
		return 0, err
	}

	return userID, tx.Commit()
}

func EnsureUniqueUsername(base string) string {
	const maxBase = 25
	if len(base) > maxBase {
		base = base[:maxBase]
	}

	candidate := base
	for i := 2; i <= 9999; i++ {
		var count int
		if err := DB.QueryRow(
			`SELECT COUNT(*) FROM users WHERE username = ?`, candidate,
		).Scan(&count); err != nil || count == 0 {
			return candidate
		}
		candidate = fmt.Sprintf("%s%d", base, i)
	}
	return candidate
}

type Notification struct {
	ID        int
	UserID    int
	ActorID   int
	ActorName string
	PostID    int
	PostTitle string
	CommentID int
	Type      string
	IsRead    bool
	CreatedAt string
}

func CreateNotification(userID, actorID, postID int, commentID *int, nType string) error {
	if userID == actorID {
		return nil
	}

	switch nType {
	case "like", "dislike":
		_, _ = DB.Exec(
			`DELETE FROM notifications WHERE user_id = ? AND actor_id = ? AND post_id = ? AND type IN ('like','dislike')`,
			userID, actorID, postID,
		)
	case "comment_like", "comment_dislike":
		if commentID != nil {
			_, _ = DB.Exec(
				`DELETE FROM notifications WHERE user_id = ? AND actor_id = ? AND comment_id = ? AND type IN ('comment_like','comment_dislike')`,
				userID, actorID, *commentID,
			)
		}
	case "message":
		_, _ = DB.Exec(
			`DELETE FROM notifications WHERE user_id = ? AND actor_id = ? AND type = 'message' AND is_read = 0`,
			userID, actorID,
		)
	}

	var pID interface{}
	if postID > 0 {
		pID = postID
	}

	var cID interface{}
	if commentID != nil {
		cID = *commentID
	}

	_, err := DB.Exec(
		`INSERT INTO notifications (user_id, actor_id, post_id, comment_id, type) VALUES (?, ?, ?, ?, ?)`,
		userID, actorID, pID, cID, nType,
	)
	return err
}

func GetUnreadNotifications(userID int) ([]Notification, error) {
	rows, err := DB.Query(`
		SELECT n.id, n.user_id, n.actor_id, u.username,
		       COALESCE(n.post_id, 0), COALESCE(p.title, ''),
		       COALESCE(n.comment_id, 0), n.type, n.is_read, n.created_at
		FROM notifications n
		INNER JOIN users u ON n.actor_id = u.id
		LEFT JOIN posts p ON n.post_id = p.id
		WHERE n.user_id = ? AND n.is_read = 0
		ORDER BY n.created_at DESC
		LIMIT 50
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notifications []Notification
	for rows.Next() {
		var n Notification
		var isRead int
		if err = rows.Scan(&n.ID, &n.UserID, &n.ActorID, &n.ActorName, &n.PostID, &n.PostTitle, &n.CommentID, &n.Type, &isRead, &n.CreatedAt); err != nil {
			return nil, err
		}
		n.IsRead = isRead != 0
		notifications = append(notifications, n)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return notifications, nil
}

func MarkAllNotificationsRead(userID int) error {
	_, err := DB.Exec(`UPDATE notifications SET is_read = 1 WHERE user_id = ? AND is_read = 0`, userID)
	return err
}

func GetPostOwnerID(postID int) (int, error) {
	var ownerID int
	err := DB.QueryRow(`SELECT user_id FROM posts WHERE id = ?`, postID).Scan(&ownerID)
	return ownerID, err
}

type UserComment struct {
	ID        int
	PostID    int
	PostTitle string
	Content   string
	CreatedAt string
}

func GetCommentsByUserID(userID int) ([]UserComment, error) {
	rows, err := DB.Query(`
		SELECT c.id, c.post_id, p.title, c.content, c.created_at
		FROM comments c
		INNER JOIN posts p ON c.post_id = p.id
		WHERE c.user_id = ?
		ORDER BY c.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []UserComment
	for rows.Next() {
		var uc UserComment
		if err = rows.Scan(&uc.ID, &uc.PostID, &uc.PostTitle, &uc.Content, &uc.CreatedAt); err != nil {
			return nil, err
		}
		uc.CreatedAt = FormatRelativeTime(uc.CreatedAt)
		comments = append(comments, uc)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return comments, nil
}

func GetDislikedPostsByUserID(userID int) ([]Post, error) {
	rows, err := DB.Query(basePostQuery+`
		INNER JOIN post_reactions pr ON p.id = pr.post_id
		WHERE pr.user_id = ? AND pr.value = -1
		ORDER BY pr.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	return scanPosts(rows)
}

type Message struct {
	ID           int    `json:"id"`
	SenderID     int    `json:"sender_id"`
	SenderName   string `json:"sender"`
	ReceiverID   int    `json:"receiver_id"`
	ReceiverName string `json:"receiver"`
	Content      string `json:"content"`
	IsRead       bool   `json:"is_read"`
	CreatedAt    string `json:"created_at"`
}

type UserWithLastMsg struct {
	ID            int    `json:"id"`
	Username      string `json:"username"`
	Online        bool   `json:"online"`
	LastMessageAt string `json:"last_message_at"`
	UnreadCount   int    `json:"unread_count"`
}

func GetUserIDByUsername(username string) (int, error) {
	var id int
	err := DB.QueryRow(`SELECT id FROM users WHERE username = ?`, username).Scan(&id)
	return id, err
}

func SaveMessage(senderID, receiverID int, content string) (int, error) {
	res, err := DB.Exec(
		`INSERT INTO messages (sender_id, receiver_id, content) VALUES (?, ?, ?)`,
		senderID, receiverID, content)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return int(id), err
}

func GetMessages(userA, userB, limit, offset int) ([]Message, error) {
	rows, err := DB.Query(`
		SELECT m.id, m.sender_id, su.username, m.receiver_id, ru.username,
		       m.content, m.is_read,
		       strftime('%Y-%m-%d %H:%M', m.created_at)
		FROM messages m
		JOIN users su ON su.id = m.sender_id
		JOIN users ru ON ru.id = m.receiver_id
		WHERE (m.sender_id = ? AND m.receiver_id = ?)
		   OR (m.sender_id = ? AND m.receiver_id = ?)
		ORDER BY m.created_at DESC
		LIMIT ? OFFSET ?`,
		userA, userB, userB, userA, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var msgs []Message
	for rows.Next() {
		var msg Message
		var isRead int
		if err := rows.Scan(&msg.ID, &msg.SenderID, &msg.SenderName,
			&msg.ReceiverID, &msg.ReceiverName,
			&msg.Content, &isRead, &msg.CreatedAt); err != nil {
			return nil, err
		}
		msg.IsRead = isRead == 1
		msgs = append(msgs, msg)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i, j := 0, len(msgs)-1; i < j; i, j = i+1, j-1 {
		msgs[i], msgs[j] = msgs[j], msgs[i]
	}
	if msgs == nil {
		msgs = []Message{}
	}
	return msgs, nil
}

func MarkMessagesRead(senderID, receiverID int) error {
	_, err := DB.Exec(
		`UPDATE messages SET is_read = 1
		 WHERE sender_id = ? AND receiver_id = ? AND is_read = 0`,
		senderID, receiverID)
	return err
}

func UnreadCount(senderID, receiverID int) (int, error) {
	var n int
	err := DB.QueryRow(
		`SELECT COUNT(*) FROM messages
		 WHERE sender_id = ? AND receiver_id = ? AND is_read = 0`,
		senderID, receiverID).Scan(&n)
	return n, err
}

func GetUsersWithLastMessage(currentUserID int) ([]UserWithLastMsg, error) {
	rows, err := DB.Query(`
		SELECT u.id, u.username, MAX(m.created_at) AS last_msg
		FROM users u
		LEFT JOIN messages m
		  ON (m.sender_id = u.id   AND m.receiver_id = ?)
		  OR (m.receiver_id = u.id AND m.sender_id = ?)
		WHERE u.id != ?
		GROUP BY u.id, u.username
		ORDER BY last_msg DESC, u.username ASC`,
		currentUserID, currentUserID, currentUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []UserWithLastMsg
	for rows.Next() {
		var u UserWithLastMsg
		var lastMsg *string
		if err := rows.Scan(&u.ID, &u.Username, &lastMsg); err != nil {
			return nil, err
		}
		if lastMsg != nil {
			u.LastMessageAt = *lastMsg
		}
		result = append(result, u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if result == nil {
		result = []UserWithLastMsg{}
	}
	return result, nil
}