package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
)

type shortenRequest struct {
	LongURL string `json:"long_url"`
}

type shortenResponse struct {
	LongURL   string `json:"long_url"`
	ShortCode string `json:"short_code"`
	ShortURL  string `json:"short_url"`
	Existed   bool   `json:"existed"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func baseURLFromRequest(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s", scheme, r.Host)
}

func handleShorten(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{Error: "Method not allowed"})
		return
	}

	var req shortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "Invalid JSON payload"})
		return
	}

	normalizedURL, err := normalizeURL(req.LongURL)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	if !isRealURL(normalizedURL) {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "URL could not be reached. Please check that it is valid and online."})
		return
	}

	record, existed, err := saveOrGetURL(normalizedURL)
	if err != nil {
		log.Printf("saveOrGetURL error: %v", err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "Failed to save URL"})
		return
	}

	baseURL := baseURLFromRequest(r)
	status := http.StatusCreated
	if existed {
		status = http.StatusOK
	}

	writeJSON(w, status, shortenResponse{
		LongURL:   record.LongURL,
		ShortCode: record.ShortURL,
		ShortURL:  fmt.Sprintf("%s/%s", baseURL, record.ShortURL),
		Existed:   existed,
	})
}

func handleListURLs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{Error: "Method not allowed"})
		return
	}

	records, err := getAllRecords()
	if err != nil {
		log.Printf("getAllRecords error: %v", err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "Failed to load URLs"})
		return
	}

	baseURL := baseURLFromRequest(r)
	resp := make([]shortenResponse, 0, len(records))
	// Return newest first for better UX.
	for i := len(records) - 1; i >= 0; i-- {
		rec := records[i]
		resp = append(resp, shortenResponse{
			LongURL:   rec.LongURL,
			ShortCode: rec.ShortURL,
			ShortURL:  fmt.Sprintf("%s/%s", baseURL, rec.ShortURL),
			Existed:   true,
		})
	}

	writeJSON(w, http.StatusOK, resp)
}

func handleRootOrRedirect(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/" {
		http.ServeFile(w, r, "static/index.html")
		return
	}

	code := strings.TrimPrefix(r.URL.Path, "/")
	if code == "" || strings.Contains(code, "/") {
		http.NotFound(w, r)
		return
	}

	longURL, err := getOriginalURL(code)
	if err != nil {
		log.Printf("getOriginalURL error: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	if longURL == "" {
		http.NotFound(w, r)
		return
	}

	if !strings.HasPrefix(longURL, "http://") && !strings.HasPrefix(longURL, "https://") {
		longURL = "https://" + longURL
	}

	http.Redirect(w, r, longURL, http.StatusFound)
}

func main() {
	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fileServer))

	mux.HandleFunc("/api/shorten", handleShorten)
	mux.HandleFunc("/api/urls", handleListURLs)

	mux.HandleFunc("/", handleRootOrRedirect)

	addr := ":8080"
	fmt.Printf("URL shortener server running at http://localhost%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
