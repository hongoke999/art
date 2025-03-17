package main

import (
	"html/template"
	"log"
	"net/http"
	"time"
)

// PageData holds dynamic data for the template
type PageData struct {
	Year int
}

func handler(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("index.html"))
	data := PageData{
		Year: time.Now().Year(),
	}

	tmpl.Execute(w, data)
}

func main() {
	// Serve static files from the "static" folder
	fs := http.FileServer(http.Dir("web"))
	http.Handle("/web/", http.StripPrefix("/web/", fs))

	http.HandleFunc("/", handler)

	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
