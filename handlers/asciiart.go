package handlers

import (
	"html/template"
	"net/http"
	"ASCII-ART-WEB/generator"
)

// AsciiArtHandler handles POST requests for ASCII art generation
func AsciiArtHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		ErrorHandler(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse form data
	err := r.ParseForm()
	if err != nil {
		ErrorHandler(w, "Bad request", http.StatusBadRequest)
		return
	}

	// Get form values
	text := r.FormValue("text")
	banner := r.FormValue("banner")

	// Validate input against the actual set of supported banners
validBanners := map[string]bool{"standard": true, "shadow": true, "thinkertoy": true}
if !validBanners[banner] {
    ErrorHandler(w, "Invalid or missing banner", http.StatusBadRequest)
    return
}

	// Generate ASCII art
	result, err := generator.Generate(text, banner)
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Prepare response data
	data := struct {
		Text   string
		Banner string
		Result string
	}{
		Text:   text,
		Banner: banner,
		Result: result,
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, data)
}

func ErrorHandler(w http.ResponseWriter, message string, status int) {
	w.WriteHeader(status)
	w.Write([]byte("STATUS: " + http.StatusText(status) + " - " + message))
}