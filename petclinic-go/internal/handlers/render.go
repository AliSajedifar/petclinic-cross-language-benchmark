package handlers

import (
	"embed"
	"html/template"
	"log"
	"net/http"
)

var pages = map[string]string{
	"welcome":        "templates/welcome.html",
	"error":          "templates/error.html",
	"owners/find":    "templates/owners/find.html",
	"owners/list":    "templates/owners/list.html",
	"owners/details": "templates/owners/details.html",
	"owners/form":    "templates/owners/form.html",
	"pets/form":      "templates/pets/form.html",
	"visits/form":    "templates/visits/form.html",
	"vets/list":      "templates/vets/list.html",
}

var templates map[string]*template.Template

// InitTemplates parses base.html combined with each page file. Called once
// at startup from main().
func InitTemplates(fsys embed.FS) {
	templates = make(map[string]*template.Template)
	for name, file := range pages {
		tmpl := template.Must(template.New("base.html").Funcs(funcMap).ParseFS(fsys, "templates/base.html", file))
		templates[name] = tmpl
	}
}

// Render executes the named page's template inside the base layout,
// automatically including any pending flash message (mirrors Flask's/EJS's
// automatic flash injection into every rendered page).
func Render(w http.ResponseWriter, r *http.Request, name string, data map[string]any) {
	tmpl, ok := templates[name]
	if !ok {
		http.Error(w, "template not found: "+name, http.StatusInternalServerError)
		return
	}
	if data == nil {
		data = map[string]any{}
	}
	data["FlashMessages"] = ReadFlash(w, r)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, "base", data); err != nil {
		log.Printf("template render error (%s): %v", name, err)
	}
}

// RenderStatus is like Render but also sets the HTTP status code first.
func RenderStatus(w http.ResponseWriter, r *http.Request, status int, name string, data map[string]any) {
	tmpl, ok := templates[name]
	if !ok {
		http.Error(w, "template not found: "+name, http.StatusInternalServerError)
		return
	}
	if data == nil {
		data = map[string]any{}
	}
	data["FlashMessages"] = ReadFlash(w, r)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := tmpl.ExecuteTemplate(w, "base", data); err != nil {
		log.Printf("template render error (%s): %v", name, err)
	}
}
