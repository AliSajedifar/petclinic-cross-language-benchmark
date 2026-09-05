package handlers

import (
	"net/http"
	"net/url"
	"strings"
)

// FlashMessage mirrors what Spring's RedirectAttributes.addFlashAttribute()
// carries across exactly one redirect (backed there by SessionFlashMapManager).
// A plain short-lived cookie achieves the same one-request lifetime here
// without needing a server-side session store.
type FlashMessage struct {
	Category string
	Message  string
}

func SetFlash(w http.ResponseWriter, category, message string) {
	value := url.QueryEscape(category) + "|" + url.QueryEscape(message)
	http.SetCookie(w, &http.Cookie{
		Name:     "flash",
		Value:    value,
		Path:     "/",
		HttpOnly: true,
	})
}

// ReadFlash returns the current flash message (if any) and clears the cookie
// so it isn't shown again on a later request.
func ReadFlash(w http.ResponseWriter, r *http.Request) []FlashMessage {
	c, err := r.Cookie("flash")
	if err != nil || c.Value == "" {
		return nil
	}
	http.SetCookie(w, &http.Cookie{Name: "flash", Value: "", Path: "/", MaxAge: -1})

	parts := strings.SplitN(c.Value, "|", 2)
	if len(parts) != 2 {
		return nil
	}
	category, _ := url.QueryUnescape(parts[0])
	message, _ := url.QueryUnescape(parts[1])
	return []FlashMessage{{Category: category, Message: message}}
}
