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

func writeRecords(records []urlRecord) error {
	updatedData, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(dataFile, updatedData, 0644)
}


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


func extractCode(stored string) string {
	if strings.HasPrefix(stored, "https://main/") && strings.HasSuffix(stored, ".com") {
		s := strings.TrimPrefix(stored, "https://main/")
		return strings.TrimSuffix(s, ".com")
	}
	return stored
}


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
