package main

import (
	"encoding/json"
	"math/rand"
	"net/http"
	"time"
)

type Request struct {
	URL string `json:"url"`
}

var urlMap = make(map[string]string)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// generate random short code
func generateCode() string {
	rand.Seed(time.Now().UnixNano())
	code := make([]byte, 6)
	for i := range code {
		code[i] = charset[rand.Intn(len(charset))]
	}
	return string(code)
}

// API to shorten URL
func shortenURL(w http.ResponseWriter, r *http.Request) {
	var req Request
	json.NewDecoder(r.Body).Decode(&req)

	code := generateCode()
	urlMap[code] = req.URL

	response := map[string]string{
		"short_url": "http://localhost:8080/" + code,
	}

	json.NewEncoder(w).Encode(response)
}

// redirect to original URL
func redirectURL(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Path[1:]
	originalURL, exists := urlMap[code]

	if exists {
		http.Redirect(w, r, originalURL, http.StatusFound)
	} else {
		http.NotFound(w, r)
	}
}

func main() {
	http.HandleFunc("/shorten", shortenURL)
	http.HandleFunc("/", redirectURL)

	http.ListenAndServe(":8080", nil)
}