package middleware

import (
	"net/http"

	"github.com/gorilla/sessions"
)

var Store = sessions.NewCookieStore([]byte("secret-key"))

func init() {

	Store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 7,
		HttpOnly: true,
		Secure:   false, // На уровне тестов и MVP пойдет, но в продакшене true
		SameSite: http.SameSiteLaxMode,
	}
}
