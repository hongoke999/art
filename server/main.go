package main

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"time"
)

// TemplateData holds dynamic data for the template
type TemplateData struct {
	Year int
	Output string
}

var tmpl = template.Must(template.ParseFiles("index.html"))

func handler(w http.ResponseWriter, r *http.Request) {

	// Parse form data
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Failed to parse form data", http.StatusBadRequest)
		return
	}

	// Get input from form
	input := r.FormValue("content")
	if input == " " {
		http.Error(w, "Input text is required", http.StatusBadRequest)
		return
	}

	data := TemplateData{
		Year: time.Now().Year(),
		Output: input,
	}

	tmpl.Execute(w, data)
}

// Handler for the home page
func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" { // Ensure only "/" is allowed
		notFoundHandler(w)
		return
	}

	// template for the main page
	data := TemplateData{
		Year: time.Now().Year(),
	}

	// Execute the template
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	err := tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Error rendering template", http.StatusInternalServerError)
	}
}

// Custom 404 handler
func notFoundHandler(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{"error": "404 - Page Not Found"})
}

func main() {
	// Serve web files from the "web" folder
	fs := http.FileServer(http.Dir("web"))
	http.Handle("/web/", http.StripPrefix("/web/", fs))

	http.HandleFunc("/", homeHandler)

	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
