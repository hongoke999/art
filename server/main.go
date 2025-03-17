package main

import (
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
	if input == "!" {
		http.Error(w, "Input text is required", http.StatusBadRequest)
		return
	}

	data := TemplateData{
		Year: time.Now().Year(),
		Output: input,
	}

	tmpl.Execute(w, data)
}

func main() {
	// Serve web files from the "web" folder
	fs := http.FileServer(http.Dir("web"))
	http.Handle("/web/", http.StripPrefix("/web/", fs))

	http.HandleFunc("/", handler)

	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
