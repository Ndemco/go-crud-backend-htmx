package main

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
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

func (p pages) render(w http.ResponseWriter, status int, name string, data any) {
	tmpl, ok := p[name]
	if !ok {
		log.Printf("render: no such page %q", name)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	// Execute into a buffer first. Writing the status and part of the body
	// before a template error would leave us unable to switch to a 500.
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "base", data); err != nil {
		log.Printf("render %q: %v", name, err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := buf.WriteTo(w); err != nil {
		log.Printf("render %q: writing response: %v", name, err)
	}
}
