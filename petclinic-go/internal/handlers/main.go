package handlers

import "net/http"

func Welcome(w http.ResponseWriter, r *http.Request) {
	Render(w, r, "welcome", map[string]any{"Title": "Welcome"})
}
