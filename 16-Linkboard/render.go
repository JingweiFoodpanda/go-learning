package main

import (
	"bytes"
	"html/template"
	"net/http"
	"path/filepath"
)

type templateData struct {
	Form            *Form
	IsAuthenticated bool
	Flash           string
	Posts           []Post
	Post            *Post
	Metadata        Metadata
	Comments        []Comment
	Filter          Filter
}

func (app *application) render(w http.ResponseWriter, r *http.Request, filename string, data *templateData) {
	fullPath := filepath.Join(app.templateDir, filename)
	headerPath := filepath.Join(app.templateDir, "header.html")
	tmpl, err := template.ParseFiles(fullPath, headerPath)
	if err != nil {
		app.errorLog.Printf("failed to parse template %s: %v", filename, err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, app.defaultTemplateData(data, r)); err != nil {
		app.errorLog.Printf("failed to execute template %s: %v", filename, err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if _, err := buf.WriteTo(w); err != nil {
		app.errorLog.Printf("failed to write response for %s: %v", filename, err)
	}
}

func (app *application) defaultTemplateData(data *templateData, r *http.Request) *templateData {
	if data == nil {
		data = &templateData{}
	}

	data.Flash = app.session.PopString(r, "flash")
	data.IsAuthenticated = app.isAuthenticated(r)
	return data
}
