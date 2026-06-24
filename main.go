package main

import (
	"forum/database"
	"forum/handler"
	"log"
	"net/http"
	"time"
)

func main() {
	database.InitDB()

	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			if err := database.CleanExpiredSessions(); err != nil {
				log.Println("Error cleaning expired sessions:", err)
			}
		}
	}()

	noCache := func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-cache")
			h.ServeHTTP(w, r)
		})
	}

	http.Handle("/static/",
		http.StripPrefix("/static/",
			noCache(http.FileServer(http.Dir("static")))))

	http.Handle("/uploads/",
		http.StripPrefix("/uploads/",
			http.FileServer(http.Dir(handler.UploadsDir))))

	http.HandleFunc("/", handler.RedirectToApp)
	http.HandleFunc("/login", handler.RedirectToApp)
	http.HandleFunc("/register", handler.RedirectToApp)
	http.HandleFunc("/home", handler.RedirectToApp)
	http.HandleFunc("/post", handler.RedirectToApp)
	http.HandleFunc("/profile", handler.RedirectToApp)
	http.HandleFunc("/auth/google", handler.GoogleLoginHandler)
	http.HandleFunc("/auth/google/callback", handler.GoogleCallbackHandler)
	http.HandleFunc("/auth/github", handler.GithubLoginHandler)
	http.HandleFunc("/auth/github/callback", handler.GithubCallbackHandler)

	http.HandleFunc("/api/login", handler.WithCORS(handler.ApiLoginHandler))
	http.HandleFunc("/api/register", handler.WithCORS(handler.ApiRegisterHandler))
	http.HandleFunc("/api/logout", handler.WithCORS(handler.ApiLogoutHandler))
	http.HandleFunc("/api/guest", handler.WithCORS(handler.ApiGuestHandler))
	http.HandleFunc("/api/upload", handler.WithCORS(handler.ApiUploadHandler))
	http.HandleFunc("/api/posts/", handler.WithCORS(handler.ApiDeletePostHandler))

	http.HandleFunc("/app", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "static/index.html")
	})

	http.HandleFunc("/ws", handler.WsHandler)

	log.Println("Server starting on http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("Error:", err)
	}
}
