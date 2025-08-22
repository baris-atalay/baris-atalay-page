package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"text/template"
)

func RenderTemplate(name string) *template.Template {
	basePath, _ := os.Getwd()
	templatePath := filepath.Join(basePath, "web", "templates", fmt.Sprintf("%s.html", name))
	return template.Must(template.ParseFiles(templatePath))
}