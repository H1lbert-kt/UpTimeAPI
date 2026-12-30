package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

type HealthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
	Version string `json:"version"`
}

type Monitor struct {
	ID             int           `json:"id"`
	Name           string        `json:"name"`
	URL            string        `json:"url"`
	Interval       int           `json:"interval"`
	Status         string        `json:"status"`
	CreatedAt      time.Time     `json:"created_at"`
	LastCheckedAt  time.Time     `json:"last_checked_at"`
	LastLatency    time.Duration `json:"last_latency"`
	LastStatusCode int           `json:"last_status_code"`
}

type CreateMonitorRequest struct {
	Name     string `json:"name"`
	URL      string `json:"url"`
	Interval int    `json:"interval"`
}

var mu sync.RWMutex
var monitors = []Monitor{}
var nextID = 1

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := HealthResponse{
		Status:  "ok",
		Service: "uptime-api",
		Version: "0.1.0",
	}
	json.NewEncoder(w).Encode(response)
}

func createMonitorHandler(w http.ResponseWriter, r *http.Request) {
	var request CreateMonitorRequest

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	request.Name = strings.TrimSpace(request.Name)
	if request.Name == "" {
		http.Error(w, "Name is required", http.StatusBadRequest)
		return
	}

	if request.Interval < 10 || request.Interval > 3600 {
		http.Error(w, "Out of interval", http.StatusBadRequest)
		return
	}

	parsedURL, err := url.Parse(request.URL)
	if err != nil || parsedURL.Host == "" {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		http.Error(w, "Only HTTP and HTTPS are allowed", http.StatusBadRequest)
		return
	}

	mu.Lock()

	monitor := Monitor{
		ID:        nextID,
		Name:      request.Name,
		URL:       request.URL,
		Interval:  request.Interval,
		Status:    "pending",
		CreatedAt: time.Now().UTC(),
	}

	monitors = append(monitors, monitor)
	nextID++
	mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(monitor)
}

func listMonitorsHandler(w http.ResponseWriter, r *http.Request) {
	mu.RLock()

	copia := append([]Monitor{}, monitors...)

	mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(copia)
}

func getMonitorHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")

	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "enter a valid id", http.StatusBadRequest)
		return
	}

	var foundMonitor Monitor
	found := false

	mu.RLock()
	for _, monitor := range monitors {
		if monitor.ID == id {
			foundMonitor = monitor
			found = true
			break
		}
	}

	mu.RUnlock()

	if !found {
		http.Error(w, "Monitor not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(foundMonitor)
}

func deleteMonitorHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")

	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "enter a valid id", http.StatusBadRequest)
		return
	}

	found := false

	mu.Lock()

	for i, monitor := range monitors {
		if monitor.ID == id {
			monitors = append(monitors[:i], monitors[i+1:]...)
			found = true
			break
		}
	}

	mu.Unlock()

	if !found {
		http.Error(w, "monitor not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("POST /monitors", createMonitorHandler)
	mux.HandleFunc("GET /monitors", listMonitorsHandler)
	mux.HandleFunc("GET /monitors/{id}", getMonitorHandler)
	mux.HandleFunc("DELETE /monitors/{id}", deleteMonitorHandler)

	log.Println("Server running on port 8080")

	results := make(chan CheckResult)

	go processResults(results)

	ctxGitHub, cancelGitHub := context.WithCancel(context.Background())
	ctxGoogle, cancelGoogle := context.WithCancel(context.Background())
	ctxGo, cancelGo := context.WithCancel(context.Background())

	go monitorURL(ctxGitHub, 1, "https://github.com", 10, results)
	go monitorURL(ctxGoogle, 2, "https://google.com", 15, results)
	go monitorURL(ctxGo, 3, "https://go.dev", 20, results)

	time.AfterFunc(30*time.Second, cancelGitHub)
	time.AfterFunc(45*time.Second, cancelGoogle)
	time.AfterFunc(60*time.Second, cancelGo)

	err := http.ListenAndServe(":8080", mux)

	if err != nil {
		log.Fatal(err)
	}
}
