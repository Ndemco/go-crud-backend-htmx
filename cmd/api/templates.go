package main

import (
	"html/template"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

// pages holds one independently-parsed template set per page, keyed by page
// name (e.g. "signup", "home"). Each set only contains base.html plus that
// page's own file, so pages can reuse block names like "content" without
// colliding in a shared global namespace.
type pages map[string]*template.Template

func loadPages(templatesDir string, names ...string) (pages, error) {
	base := filepath.Join(templatesDir, "base.html")

	p := make(pages, len(names))
	for _, name := range names {
		tmpl, err := template.ParseFiles(base, filepath.Join(templatesDir, name+".html"))
		if err != nil {
			return nil, err
		}
		p[name] = tmpl
	}
	return p, nil
}

func (p pages) render(c *gin.Context, status int, name string, data any) {
	tmpl, ok := p[name]
	if !ok {
		c.Status(http.StatusInternalServerError)
		return
	}

	c.Status(status)
	c.Header("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(c.Writer, "base", data); err != nil {
		c.Status(http.StatusInternalServerError)
	}
}
