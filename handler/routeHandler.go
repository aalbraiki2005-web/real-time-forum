package handler

import (
	"fmt"
	"forum/database"
	"net/http"
	"regexp"
	"strings"
)

type ErrorData struct {
	Code    int
	Title   string
	Message string
	Emoji   string
}

var errorMessages = map[int]ErrorData{
	400: {Code: 400, Title: "Bad Request!", Message: "Sorry, we couldn't understand your request. There seems to be an error in the data sent.", Emoji: "⚠️"},
	401: {Code: 401, Title: "Unauthorized!", Message: "You need to be logged in to view this page. Please sign in and try again.", Emoji: "🔒"},
	403: {Code: 403, Title: "Access Forbidden!", Message: "Sorry, you don't have permission to access this page. Please contact the administrator if you believe this is an error.", Emoji: "⛔"},
	404: {Code: 404, Title: "Page Not Found!", Message: "Sorry, the page you're looking for doesn't exist. It may have been deleted or moved to another location.", Emoji: "🔍"},
	405: {Code: 405, Title: "Method Not Allowed!", Message: "Sorry, the request method used is not allowed for this resource.", Emoji: "🚫"},
	413: {Code: 413, Title: "Payload Too Large!", Message: "Sorry, the data you tried to send is too large. Please reduce the size and try again.", Emoji: "📦"},
	429: {Code: 429, Title: "Too Many Requests!", Message: "You're doing that too fast. Please slow down and try again in a moment.", Emoji: "⏳"},
	500: {Code: 500, Title: "Internal Server Error!", Message: "Sorry, something went wrong on our server. We're working to fix the issue. Please try again later.", Emoji: "💥"},
	503: {Code: 503, Title: "Service Unavailable!", Message: "Sorry, the service is temporarily unavailable. Please try again in a few moments.", Emoji: "🔌"},
}

func RenderError(w http.ResponseWriter, r *http.Request, statusCode int) {
	errData, exists := errorMessages[statusCode]
	if !exists {
		errData = ErrorData{Code: statusCode, Title: "Error!", Message: "An unexpected error occurred.", Emoji: "❗"}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statusCode)
	fmt.Fprintf(w, `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>%d - %s</title>
<style>
  *{box-sizing:border-box;margin:0;padding:0}
  body{font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;
    min-height:100vh;display:flex;align-items:center;justify-content:center;
    background:#0f172a;color:#e2e8f0;padding:24px}
  .err-card{text-align:center;max-width:480px;background:#1e293b;
    border:1px solid #334155;border-radius:16px;padding:48px 32px;
    box-shadow:0 10px 40px rgba(0,0,0,.4)}
  .err-emoji{font-size:72px;line-height:1;margin-bottom:16px}
  .err-code{font-size:64px;font-weight:800;color:#60a5fa;line-height:1}
  .err-title{font-size:24px;font-weight:700;margin:12px 0 8px}
  .err-msg{font-size:15px;color:#94a3b8;line-height:1.6;margin-bottom:28px}
  .err-back{display:inline-block;cursor:pointer;border:none;
    background:#3b82f6;color:#fff;font-size:15px;font-weight:600;
    padding:12px 28px;border-radius:10px;transition:background .15s}
  .err-back:hover{background:#2563eb}
</style>
</head>
<body>
  <div class="err-card">
    <div class="err-emoji">%s</div>
    <div class="err-code">%d</div>
    <div class="err-title">%s</div>
    <p class="err-msg">%s</p>
    <button class="err-back" onclick="history.length>1?history.back():location.href='/'">← Go Back</button>
  </div>
</body>
</html>`, errData.Code, errData.Title, errData.Emoji, errData.Code, errData.Title, errData.Message)
}

func getSession(r *http.Request) (database.Session, bool) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return database.Session{}, false
	}
	session, err := database.GetSession(cookie.Value)
	if err != nil {
		return database.Session{}, false
	}
	return session, true
}

func removeDuplicates(ids []int) []int {
	seen := make(map[int]bool)
	result := make([]int, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			result = append(result, id)
		}
	}
	return result
}

func RedirectToApp(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/app", http.StatusSeeOther)
}

func clearSession(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie("session_id"); err == nil {
		database.DeleteSession(cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

var emailCharRe = regexp.MustCompile(`^[a-zA-Z0-9._%+\-@]+$`)

func validateEmail(email string) error {
	if len(email) < 6 || len(email) > 254 {
		return fmt.Errorf("invalid email")
	}

	atCount, atIndex := 0, -1
	for i, ch := range email {
		if ch == '@' {
			atCount++
			atIndex = i
		}
	}
	if atCount != 1 {
		return fmt.Errorf("invalid email")
	}

	localPart := email[:atIndex]
	domainPart := email[atIndex+1:]

	if len(localPart) == 0 || len(localPart) > 64 || len(domainPart) == 0 {
		return fmt.Errorf("invalid email")
	}

	dotIndex := -1
	for i := len(domainPart) - 1; i >= 0; i-- {
		if domainPart[i] == '.' {
			dotIndex = i
			break
		}
	}
	if dotIndex <= 0 || dotIndex == len(domainPart)-1 {
		return fmt.Errorf("invalid email")
	}
	if len(domainPart[dotIndex+1:]) < 2 {
		return fmt.Errorf("invalid email")
	}

	if !emailCharRe.MatchString(email) {
		return fmt.Errorf("invalid email")
	}
	return nil
}

var usernameRe = regexp.MustCompile(`^[a-zA-Z0-9_\-]{3,30}$`)

func validateUsername(username string) error {
	if !usernameRe.MatchString(username) {
		return fmt.Errorf("invalid username")
	}
	for _, ch := range username {
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') {
			return nil
		}
	}
	return fmt.Errorf("invalid username: must contain at least one letter")
}

func validatePassword(password, username, email string) error {
	if len(password) < 8 {
		return fmt.Errorf("Password must be at least 8 characters long")
	}
	if len(password) > 64 {
		return fmt.Errorf("Password must not exceed 64 characters")
	}
	if password[0] == ' ' || password[len(password)-1] == ' ' {
		return fmt.Errorf("Password must not start or end with a space")
	}

	hasLetter, hasNumber := false, false
	for _, ch := range password {
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') {
			hasLetter = true
		}
		if ch >= '0' && ch <= '9' {
			hasNumber = true
		}
	}
	if !hasLetter {
		return fmt.Errorf("Password must contain at least one letter")
	}
	if !hasNumber {
		return fmt.Errorf("Password must contain at least one number")
	}

	passwordLower := strings.ToLower(password)

	if u := strings.ToLower(username); u != "" && strings.Contains(passwordLower, u) {
		return fmt.Errorf("Password must not contain your username")
	}
	if e := strings.ToLower(email); e != "" && strings.Contains(passwordLower, e) {
		return fmt.Errorf("Password must not contain your email")
	}
	if i := strings.Index(email, "@"); i > 0 {
		if local := strings.ToLower(email[:i]); local != "" && strings.Contains(passwordLower, local) {
			return fmt.Errorf("Password must not contain your email")
		}
	}
	return nil
}
