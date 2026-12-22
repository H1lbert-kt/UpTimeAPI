package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	var response HealthResponse

	healthHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected %d, got %d", http.StatusOK, rec.Code)
	}

	header := rec.Header().Get("Content-Type")

	if header != "application/json" {
		t.Errorf("expected %s, got %s", "application/json", header)
	}

	err := json.NewDecoder(rec.Body).Decode(&response)

	if err != nil {
		t.Fatalf("failed to decode response %v", err)
	}

	if response.Status != "ok" {
		t.Errorf("expected status %q, got %q", "ok", response.Status)
	}

	if response.Service != "uptime-api" {
		t.Errorf("expected service %q, got %q", "uptime-api", response.Service)
	}

	if response.Version != "0.1.0" {
		t.Errorf("expected version %q, got %q", "0.1.0", response.Version)
	}
}

func TestCreateMonitorHandler(t *testing.T) {
	resetState()

	body := strings.NewReader(`{
    "name": "GitHub",
    "url": "https://github.com",
    "interval": 60
}`)

	req := httptest.NewRequest(http.MethodPost, "/monitors", body)
	rec := httptest.NewRecorder()

	req.Header.Set("Content-Type", "application/json")

	createMonitorHandler(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("expected %d, got %d", http.StatusCreated, rec.Code)
	}

	var response Monitor

	err := json.NewDecoder(rec.Body).Decode(&response)

	if err != nil {
		t.Fatalf("failed to decode response %v", err)
	}

	if response.ID != 1 {
		t.Fatalf("expected %d, got %d", 1, response.ID)
	}

	if response.Name != "GitHub" {
		t.Fatalf("expected %q, got %q", "GitHub", response.Name)
	}

	if response.URL != "https://github.com" {
		t.Fatalf("expected %q, got %q", "https://github.com", response.URL)
	}

	if response.Interval != 60 {
		t.Fatalf("expected %d, got %d", 60, response.Interval)
	}

	if response.Status != "pending" {
		t.Fatalf("expected %q, got %q", "pending", response.Status)
	}

	if response.CreatedAt.IsZero() {
		t.Fatal("created_at must not be zero")
	}

	mu.RLock()
	copia := append([]Monitor{}, monitors...)
	mu.RUnlock()

	if len(copia) != 1 {
		t.Fatalf("expected %d, got %d", 1, len(copia))
	}

	storedMonitor := copia[0]

	if storedMonitor.ID != response.ID {
		t.Errorf("expected %d, got %d", response.ID, storedMonitor.ID)
	}

	if storedMonitor.Name != response.Name {
		t.Errorf("expected %q, got %q", response.Name, storedMonitor.Name)
	}

}

func TestCreateMonitorValidation(t *testing.T) {
	tests := []struct {
		name           string
		body           string
		expectedCode   int
		expectedCount  int
		expectedNextID int
	}{
		{
			name:           "Invalid JSON",
			body:           `{name:`,
			expectedCode:   http.StatusBadRequest,
			expectedCount:  0,
			expectedNextID: 1,
		},
		{
			name: "Empty name",
			body: `{
        		"name": "",
        		"url": "https://github.com",
        		"interval": 60
    		}`,
			expectedCode:   http.StatusBadRequest,
			expectedCount:  0,
			expectedNextID: 1,
		},
		{
			name: "name containing only spaces",
			body: `{
        		"name": "      ",
        		"url": "https://github.com",
        		"interval": 60
    		}`,
			expectedCode:   http.StatusBadRequest,
			expectedCount:  0,
			expectedNextID: 1,
		},
		{
			name: "Interval below minimum",
			body: `{
        		"name": "GitHub",
        		"url": "https://github.com",
        		"interval": 9
    		}`,
			expectedCode:   http.StatusBadRequest,
			expectedCount:  0,
			expectedNextID: 1,
		},
		{
			name: "Interval above maximum",
			body: `{
        		"name": "GitHub",
        		"url": "https://github.com",
        		"interval": 3601
    		}`,
			expectedCode:   http.StatusBadRequest,
			expectedCount:  0,
			expectedNextID: 1,
		},
		{
			name: "url without host",
			body: `{
        		"name": "GitHub",
        		"url": "https:",
        		"interval": 60
    		}`,
			expectedCode:   http.StatusBadRequest,
			expectedCount:  0,
			expectedNextID: 1,
		},
		{
			name: "wrong protocol",
			body: `{
        		"name": "GitHub",
        		"url": "ftp://github.com",
        		"interval": 60
    		}`,
			expectedCode:   http.StatusBadRequest,
			expectedCount:  0,
			expectedNextID: 1,
		},
		{
			name: "correct maximum interval",
			body: `{
        		"name": "GitHub",
        		"url": "https://github.com",
        		"interval": 3600
    		}`,
			expectedCode:   http.StatusCreated,
			expectedCount:  1,
			expectedNextID: 2,
		},
		{
			name: "correct minimum interval",
			body: `{
        		"name": "GitHub",
        		"url": "https://github.com",
        		"interval": 10
    		}`,
			expectedCode:   http.StatusCreated,
			expectedCount:  1,
			expectedNextID: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetState()
			body := strings.NewReader(tt.body)
			req := httptest.NewRequest(http.MethodPost, "/monitors", body)
			req.Header.Set("Content-Type", "application/json")

			rec := httptest.NewRecorder()
			createMonitorHandler(rec, req)

			if rec.Code != tt.expectedCode {
				t.Errorf("expected %d, got %d", tt.expectedCode, rec.Code)
			}

			mu.RLock()

			count := len(monitors)
			currentNextID := nextID

			mu.RUnlock()

			if count != tt.expectedCount {
				t.Errorf("expected monitor count %d, got %d",
					tt.expectedCount, count)
			}

			if currentNextID != tt.expectedNextID {
				t.Errorf("expected next ID %d, got %d",
					tt.expectedNextID, currentNextID)
			}
		})
	}
}

func resetState() {
	mu.Lock()

	monitors = []Monitor{}
	nextID = 1

	mu.Unlock()
}
