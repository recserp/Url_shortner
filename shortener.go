package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	pool     = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz123456789"
	dataFile = "urls.json"
	codeLen  = 6
)

var fileMu sync.Mutex

type urlRecord struct {
	LongURL  string `json:"long_url"`
	ShortURL string `json:"short_url"`
}

// normalizeURL ensures the URL has an http/https scheme and valid structure.
func normalizeURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", errors.New("URL cannot be empty")
	}

	if !strings.HasPrefix(trimmed, "http://") && !strings.HasPrefix(trimmed, "https://") {
		trimmed = "https://" + trimmed
	}

	parsed, err := url.ParseRequestURI(trimmed)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return "", errors.New("please enter a valid URL (e.g. https://example.com)")
	}

	return trimmed, nil
}

// readRecords loads all records from urls.json safely (caller should hold fileMu).
func readRecords() ([]urlRecord, error) {
	data, err := os.ReadFile(dataFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []urlRecord{}, nil
		}
		return nil, err
	}

	if len(bytes.TrimSpace(data)) == 0 {
		return []urlRecord{}, nil
	}

	var records []urlRecord
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, err
	}
	return records, nil
}

// writeRecords writes all records to urls.json safely (caller should hold fileMu).
func writeRecords(records []urlRecord) error {
	updatedData, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(dataFile, updatedData, 0644)
}

// generateShortCode produces a unique 6-character code not yet present in records.
func generateShortCode(records []urlRecord) string {
	existing := make(map[string]struct{}, len(records))
	for _, r := range records {
		existing[extractCode(r.ShortURL)] = struct{}{}
	}

	for {
		var b strings.Builder
		b.Grow(codeLen)
		for i := 0; i < codeLen; i++ {
			b.WriteByte(pool[rand.IntN(len(pool))])
		}
		code := b.String()
		if _, exists := existing[code]; !exists {
			return code
		}
	}
}

// extractCode supports both plain codes ("Ab12Cd") and legacy "https://main/Ab12Cd.com" entries.
func extractCode(stored string) string {
	if strings.HasPrefix(stored, "https://main/") && strings.HasSuffix(stored, ".com") {
		s := strings.TrimPrefix(stored, "https://main/")
		return strings.TrimSuffix(s, ".com")
	}
	return stored
}

// isRealURL verifies that the target URL responds to HEAD (falling back to GET if HEAD is blocked).
func isRealURL(inputURL string) bool {
	client := http.Client{
		Timeout: 5 * time.Second,
	}

	req, err := http.NewRequest(http.MethodHead, inputURL, nil)
	if err != nil {
		return false
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; URLShortener/1.0)")

	res, err := client.Do(req)
	if err == nil {
		res.Body.Close()
		if res.StatusCode >= 200 && res.StatusCode < 400 {
			return true
		}
		// Some servers disallow HEAD requests; retry with GET below.
		if res.StatusCode != http.StatusMethodNotAllowed && res.StatusCode != http.StatusForbidden {
			return false
		}
	}

	getReq, err := http.NewRequest(http.MethodGet, inputURL, nil)
	if err != nil {
		return false
	}
	getReq.Header.Set("User-Agent", "Mozilla/5.0 (compatible; URLShortener/1.0)")

	getRes, err := client.Do(getReq)
	if err != nil {
		return false
	}
	defer getRes.Body.Close()

	return getRes.StatusCode >= 200 && getRes.StatusCode < 400
}

// saveOrGetURL returns an existing record for inputURL or creates and persists a new one.
func saveOrGetURL(inputURL string) (urlRecord, bool, error) {
	fileMu.Lock()
	defer fileMu.Unlock()

	records, err := readRecords()
	if err != nil {
		return urlRecord{}, false, fmt.Errorf("failed to read records: %w", err)
	}

	for _, record := range records {
		if record.LongURL == inputURL {
			return urlRecord{
				LongURL:  record.LongURL,
				ShortURL: extractCode(record.ShortURL),
			}, true, nil
		}
	}

	code := generateShortCode(records)
	newRecord := urlRecord{
		LongURL:  inputURL,
		ShortURL: code,
	}

	records = append(records, newRecord)
	if err := writeRecords(records); err != nil {
		return urlRecord{}, false, fmt.Errorf("failed to save record: %w", err)
	}

	return newRecord, false, nil
}

// getOriginalURL looks up a short code and returns the corresponding long URL.
func getOriginalURL(code string) (string, error) {
	fileMu.Lock()
	defer fileMu.Unlock()

	records, err := readRecords()
	if err != nil {
		return "", err
	}

	for _, record := range records {
		if extractCode(record.ShortURL) == code || record.ShortURL == code {
			return record.LongURL, nil
		}
	}
	return "", nil
}

// getAllRecords returns all stored records with normalized short codes.
func getAllRecords() ([]urlRecord, error) {
	fileMu.Lock()
	defer fileMu.Unlock()

	records, err := readRecords()
	if err != nil {
		return nil, err
	}

	normalized := make([]urlRecord, len(records))
	for i, r := range records {
		normalized[i] = urlRecord{
			LongURL:  r.LongURL,
			ShortURL: extractCode(r.ShortURL),
		}
	}
	return normalized, nil
}
