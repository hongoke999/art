package main

import (
	"art-decoder/cmd"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"time"
)

// TemplateData holds dynamic data for the template
type TemplateData struct {
	Year int
	Content string
	Result string
	DefaultAction string
	StatusMessage string
	StatusCode string
}

var tmpl = template.Must(template.ParseFiles("web/templates/index.html"))

// ********************************** middleware ***************************************

// Custom ResponseWriter to capture the HTTP status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}


func statusCodeInfo(code int) string{
	statusCodeMap := map[int]string{
		200: "OK",
		201: "Created",
		202: "Accepted",
		400: "Bad Request",
		404: "Not Found",
		405: "Method Not Allowed",
	}
	return statusCodeMap[code]
}

// Override WriteHeader to capture the status code
func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code // Always set status code
	rw.ResponseWriter.WriteHeader(code)
}

// Middleware to log HTTP method, URL, and response status
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(rw, r)

		// Log request details and response status
		if r.URL.Path != "/favicon.ico" && r.URL.Path != "/web/css/style.css" && r.URL.Path != "/web/images/art-background.jpg" {
			log.Printf("[%s] %s -> HTTP%d %s", r.Method, r.URL.Path, rw.statusCode, statusCodeInfo(rw.statusCode))
		}
	})
}

// ********************************** handlers ***************************************

// Handler for the home page
func indexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" { // Ensure only "/" is allowed
		notFoundHandler(w)
		return
	}

	input := r.FormValue("content")

	if r.URL.Path == "/" && r.Method == http.MethodPost && input == "" {
		errorMessage(w, input, "Input is required. Please select either decode or encode operation.")
		return
	}
	
	if r.URL.Path == "/" && r.Method == http.MethodPost && input != "" {
		errorMessage(w, input, "Please select either decode or encode operation.")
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
	executeTemplate(w, "404 - Page Not Found", http.StatusNotFound)
}

func decodeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		executeTemplate(w, "405 - Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Failed to parse form data", http.StatusBadRequest)
		return
	}

	encodedText := r.FormValue("content")
	if encodedText == "" {
		w.WriteHeader(http.StatusBadRequest)
		tmpl.Execute(w, TemplateData{StatusMessage: "HTTP" + strconv.Itoa(http.StatusBadRequest) + " - Input is required", Year: time.Now().Year()})
		return
	}

	if r.FormValue("action") == "select" {
		errorMessage(w, encodedText, "Please select either decode or encode operation.")
		return
	} 

	decodedText, err := decodeArt(encodedText)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		tmpl.Execute(w, TemplateData{Content: encodedText, StatusMessage: "HTTP" + strconv.Itoa(http.StatusBadRequest) + " - " + err.Error(), Year: time.Now().Year()})
		return
	}

	// Render template with the decoded result
	data := TemplateData{
		Content: encodedText,
		Result:  decodedText,
		Year:    time.Now().Year(),
		StatusCode: fmt.Sprintf("HTTP %d - Success!", http.StatusAccepted),
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusAccepted) // Must be before writing response body
	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Error rendering template", http.StatusInternalServerError)
	}
}

func decodeArt(encoded string) (string, error) {
	decoded, err := cmd.Decode(encoded)
	if err != nil {
		return "", fmt.Errorf("%w", err)
	}
	return decoded, nil
}

func encodeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		executeTemplate(w, "405 - Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Failed to parse form data", http.StatusBadRequest)
		return
	}

	decodedText := r.FormValue("content")
	if decodedText == "" {
		w.WriteHeader(http.StatusBadRequest)
		tmpl.Execute(w, TemplateData{StatusMessage: "HTTP" + strconv.Itoa(http.StatusBadRequest) + " - Input is required", Year: time.Now().Year()})
		return
	}

	if r.FormValue("action") == "select" {
		errorMessage(w, decodedText, "Please select either decode or encode operation.")
		return
	} 

	encodedOutput, err := encodeArt(decodedText)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		tmpl.Execute(w, TemplateData{Content: decodedText, StatusMessage: "HTTP" + strconv.Itoa(http.StatusBadRequest) + " - " + err.Error(), Year: time.Now().Year()})
		return
	}

	data := TemplateData{
		Content: decodedText,
		Result:  encodedOutput,
		Year:    time.Now().Year(),
		StatusCode: fmt.Sprintf("HTTP %d - Success!", http.StatusAccepted),
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusAccepted) // Ensure it's set before writing response body
	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Error rendering template", http.StatusInternalServerError)
	}
}


func encodeArt(input string) (string, error) {
	encoded, err := cmd.Encode(input)
	if err != nil {
		return "", fmt.Errorf("%w", err)
	}
	return encoded, nil
}


func errorMessage(wr http.ResponseWriter, input, msg string) {
	wr.WriteHeader(http.StatusBadRequest)
	tmpl.Execute(wr, TemplateData{Content: input, StatusMessage: "HTTP" + strconv.Itoa(http.StatusBadRequest) + " - " + msg, Year: time.Now().Year()})
}

func executeTemplate(wr http.ResponseWriter, message string, statusCode int) {
		var tmpl = template.Must(template.ParseFiles("web/templates/error.html"))
		wr.Header().Set("Content-Type", "text/html; charset=utf-8")
    wr.WriteHeader(statusCode)
		tmpl.Execute(wr, TemplateData{StatusMessage: message, Year: time.Now().Year()})
}

// ********************************** main ***************************************

func main() {
	mux := http.NewServeMux()

	// Serve web files from the "web" folder
	fs := http.FileServer(http.Dir("web"))
	mux.Handle("/web/", http.StripPrefix("/web/", fs))
	mux.Handle("/favicon.ico", fs) // Serve favicon explicitly

	// Register handlers
	mux.HandleFunc("/", indexHandler)
	mux.HandleFunc("/decoder", decodeHandler)
	mux.HandleFunc("/encoder", encodeHandler)

	// Wrap with logging middleware
	loggedMux := loggingMiddleware(mux)

		// Configure the HTTP server with timeouts
	server := &http.Server{
		Addr:         ":8080",
		Handler:      loggedMux, 
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	log.Println("Server running at http://localhost:8080")
	log.Fatal(server.ListenAndServe())
}


		// var tmpl = template.Must(template.ParseFiles("web/templates/error.html"))
		// w.Header().Set("Content-Type", "text/html; charset=utf-8")
    // w.WriteHeader(http.StatusNotFound)
		// tmpl.Execute(w, TemplateData{StatusMessage: "404 - Page Not Found", Year: time.Now().Year()})

		// var tmpl = template.Must(template.ParseFiles("web/templates/error.html"))
		// w.Header().Set("Content-Type", "text/html; charset=utf-8")
    // w.WriteHeader(http.StatusMethodNotAllowed)
		// tmpl.Execute(w, TemplateData{StatusMessage: "405 - Method Not Allowed", Year: time.Now().Year()})

		// var tmpl = template.Must(template.ParseFiles("web/templates/error.html"))
		// w.Header().Set("Content-Type", "text/html; charset=utf-8")
    // w.WriteHeader(http.StatusMethodNotAllowed)
		// tmpl.Execute(w, TemplateData{StatusMessage: "405 - Method Not Allowed", Year: time.Now().Year()})