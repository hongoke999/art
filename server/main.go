package main

import (
	"art-decoder/cmd"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"time"
)

// TemplateData holds dynamic data for the template
type TemplateData struct {
	Year int
	Content string
	Result string
	DefaultAction string
	StatusMessage string
}

var tmpl = template.Must(template.ParseFiles("web/templates/index.html"))

// func handler(w http.ResponseWriter, r *http.Request) {

// 	// Parse form data
// 	err := r.ParseForm()
// 	if err != nil {
// 		http.Error(w, "Failed to parse form data", http.StatusBadRequest)
// 		return
// 	}

// 	// Get input from form
// 	input := r.FormValue("content")
// 	if input == " " {
// 		http.Error(w, "Input text is required", http.StatusBadRequest)
// 		return
// 	}

// 	data := TemplateData{
// 		Year: time.Now().Year(),
// 		Output: input,
// 		DefaultAction: "/decoder",
// 	}

// 	tmpl.Execute(w, data)
// }

// Handler for the home page
func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" { // Ensure only "/" is allowed
		notFoundHandler(w)
		return
	}

	// template for the main page
	data := TemplateData{
		Year: time.Now().Year(),
		DefaultAction: "/decoder",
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
    w.Header().Set("Content-Type", "text/plain")
    w.WriteHeader(http.StatusNotFound)
    fmt.Fprint(w, "404 - Page Not Found")
}

func decodeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	// Parse form data
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Failed to parse form data", http.StatusBadRequest)
		return
	}

	// Get input from form
	encodedText := r.FormValue("content")
	if encodedText == "" {
		http.Error(w, "Input text is required", http.StatusBadRequest)
		return
	}

	// Process the input
	decodedText, err := decodeArt(encodedText)
	if err != nil {
		log.Println("Decoding error:", err)
		http.Error(w, fmt.Sprintf("Decoding error: %s", err.Error()), http.StatusInternalServerError)
		return
	}

	// Render the updated template with the output
	data := TemplateData{
		Content: encodedText,
		Result:   decodedText,
		StatusMessage: "Decoding successful!",
		Year:         time.Now().Year(),
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Error rendering template", http.StatusInternalServerError)
	}

	// w.Header().Set("Content-Type", "text/plain")
	// w.WriteHeader(http.StatusOK) // HTTP 200 OK status
	// w.Write([]byte("Decoded Content: " + r.FormValue("content")))
}

func decodeArt(encoded string) (string, error) {
	decoded, err := cmd.Decode(encoded)
	if err != nil {
		return "", fmt.Errorf("decoding failed: %w", err)
	}
	return decoded, nil
}

func encodeHandler(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodPost {
		http.Error(w, `{"error": "Invalid request method"}`, http.StatusMethodNotAllowed)
		return
	}

	// Parse form data
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Failed to parse form data", http.StatusBadRequest)
		return
	}

	// Get input from form
	decodedText := r.FormValue("content")
	if decodedText == "" {
		http.Error(w, "Input text is required", http.StatusBadRequest)
		return
	}

	encodedOutput, err := encodeArt(decodedText)
	if err != nil {
		log.Println("Encoding error:", err)
		http.Error(w, fmt.Sprintf(`{"error": "%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	// Render the template with updated output
	data := TemplateData{
		Content: decodedText,
		Result: encodedOutput,
		StatusMessage: "Encoding successful!",
		Year:         time.Now().Year(),
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Error rendering template", http.StatusInternalServerError)
	}

	// w.Header().Set("Content-Type", "text/plain")
	// w.WriteHeader(http.StatusOK) // HTTP 200 OK status
	// w.Write([]byte("Encoded Content: " + r.FormValue("content")))
}

func encodeArt(input string) (string, error) {
	encoded, err := cmd.Encode(input)
	if err != nil {
		return "", fmt.Errorf("encoding failed: %w", err)
	}
	return encoded, nil
}

func main() {
	// Serve web files from the "web" folder
	fs := http.FileServer(http.Dir("web"))
	http.Handle("/web/", http.StripPrefix("/web/", fs))

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/decoder", decodeHandler)
	http.HandleFunc("/encoder", encodeHandler)

	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
