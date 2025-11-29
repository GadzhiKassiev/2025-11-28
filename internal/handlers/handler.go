package handlers

import (
	"encoding/json"
	"fmt"
	"link_checker/internal/checker"
	"link_checker/internal/pdf"
	"link_checker/internal/storage"
	"net/http"
)

var store *storage.Storage

func InitStorage(storagePath string) error {
	var err error
	store, err = storage.New(storagePath)
	return err
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	http.ServeFile(w, r, "static/index.html")
}

func CheckHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request struct {
		Links []string `json:"links"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid JSON format", http.StatusBadRequest)
		return
	}

	if len(request.Links) == 0 {
		http.Error(w, "No links provided", http.StatusBadRequest)
		return
	}

	results := make(map[string]string)
	for _, link := range request.Links {
		status := checker.CheckLink(link)
		results[link] = status
	}

	linksNum, err := store.AddLinkSet(results)
	if err != nil {
		http.Error(w, "Failed to save results", http.StatusInternalServerError)
		return
	}

	response := struct {
		Links    map[string]string `json:"links"`
		LinksNum int               `json:"links_num"`
	}{
		Links:    results,
		LinksNum: linksNum,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		fmt.Printf("Failed to encode response: %v\n", err)
	}
}

func ReportHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request struct {
		LinksList []int `json:"links_list"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid JSON format", http.StatusBadRequest)
		return
	}

	if len(request.LinksList) == 0 {
		http.Error(w, "No links numbers provided", http.StatusBadRequest)
		return
	}

	linkSets, err := store.GetLinkSets(request.LinksList)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	pdfBytes, err := pdf.GenerateReport(linkSets)
	if err != nil {
		http.Error(w, "Failed to generate PDF", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=report.pdf")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(pdfBytes)))

	if _, err := w.Write(pdfBytes); err != nil {
		fmt.Printf("Failed to write PDF response: %v\n", err)
	}
}
