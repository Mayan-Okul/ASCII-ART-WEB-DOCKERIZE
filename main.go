package main

import (
    "ASCII-ART-WEB/handlers"
    "log"
    "net/http"
)

func main() {
    http.HandleFunc("/", handlers.HomeHandler)
    http.HandleFunc("/ascii-art", handlers.AsciiArtHandler)

    log.Println("Server starting on http://localhost:8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}