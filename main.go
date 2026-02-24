package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type CreateBookRequest struct {
	Title          string   `json:"title" binding:"required"`
	Author         string   `json:"author" binding:"required"`
	ISBN           string   `json:"isbn" binding:"required"`
	CoverURL       string   `json:"cover_url" binding:"required"`
	Description    string   `json:"description" binding:"required"`
	Category       string   `json:"category" binding:"required"`
	Tags           []string `json:"tags" binding:"required"`
	Topics         []string `json:"topics" binding:"required"`
	PhysicalCode   string   `json:"physical_code"`
	MaxReadingDays int      `json:"max_reading_days"`
}

func BatchUploadCSV(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		return
	}

	// Parse uploaded file from form-data
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "file is required", http.StatusBadRequest)
		return
	}

	ct := header.Header.Get("Content-Type")
	if ct != "text/csv" && ct != "application/vnd.ms-excel" {
		http.Error(w, "Only CSV files are allowed", http.StatusBadRequest)
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		http.Error(w, "failed to parse CSV", http.StatusInternalServerError)
		return
	}

	var books []CreateBookRequest

	for i, record := range records {
		// Skip header row if present
		if i == 0 && strings.TrimSpace(record[0]) == "title" {
			continue
		}

		// Validate mandatory fields (everything except PhysicalCode, MaxReadingDays)
		if len(record) < 8 ||
			strings.TrimSpace(record[0]) == "" || // Title
			strings.TrimSpace(record[1]) == "" || // Author
			strings.TrimSpace(record[2]) == "" || // ISBN
			strings.TrimSpace(record[3]) == "" || // CoverURL
			strings.TrimSpace(record[4]) == "" || // Description
			strings.TrimSpace(record[5]) == "" || // Category
			strings.TrimSpace(record[6]) == "" || // Tags
			strings.TrimSpace(record[7]) == "" { // Topics

			http.Error(w, fmt.Sprintf("Invalid data at row %d", i), http.StatusBadRequest)
			return
		}

		// Parse tags and topics inline
		tags := []string{}
		for _, t := range strings.Split(record[6], ",") {
			if trimmed := strings.TrimSpace(t); trimmed != "" {
				tags = append(tags, trimmed)
			}
		}

		topics := []string{}
		for _, t := range strings.Split(record[7], ",") {
			if trimmed := strings.TrimSpace(t); trimmed != "" {
				topics = append(topics, trimmed)
			}
		}

		// Optional fields
		physicalCode := ""
		if len(record) > 8 {
			physicalCode = strings.TrimSpace(record[8])
		}

		maxReadingDays := 0
		if len(record) > 9 && strings.TrimSpace(record[9]) != "" {
			if val, err := strconv.Atoi(strings.TrimSpace(record[9])); err == nil {
				maxReadingDays = val
			}
		}

		books = append(books, CreateBookRequest{
			Title:          strings.TrimSpace(record[0]),
			Author:         strings.TrimSpace(record[1]),
			ISBN:           strings.TrimSpace(record[2]),
			CoverURL:       strings.TrimSpace(record[3]),
			Description:    strings.TrimSpace(record[4]),
			Category:       strings.TrimSpace(record[5]),
			Tags:           tags,
			Topics:         topics,
			PhysicalCode:   physicalCode,
			MaxReadingDays: maxReadingDays,
		})
	}

	// If validation passed, return all books
	response := map[string]interface{}{
		"success_count": len(books),
		"books":         books,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/upload-csv", BatchUploadCSV)
	// Serve uploaded images
	mux.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("./uploads"))))
	// Register image upload routes
	RegisterImageRoutes(mux)

	fmt.Println("Server running at http://localhost:3000")
	http.ListenAndServe(":3000", mux)
}
