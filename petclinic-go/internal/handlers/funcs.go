package handlers

import (
	"html/template"
	"strings"

	"petclinic-go/internal/models"
)

var funcMap = template.FuncMap{
	"add": func(a, b int) int { return a + b },
	"sub": func(a, b int) int { return a - b },
	"petNames": func(pets []*models.Pet) string {
		names := make([]string, len(pets))
		for i, p := range pets {
			names[i] = p.Name
		}
		return strings.Join(names, ", ")
	},
	"specialtyNames": func(specs []*models.Specialty) string {
		names := make([]string, len(specs))
		for i, s := range specs {
			names[i] = s.Name
		}
		return strings.Join(names, ", ")
	},
}
