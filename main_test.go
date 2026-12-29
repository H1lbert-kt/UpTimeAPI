package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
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

func TestListMonitorsEmpty(t *testing.T) {
	resetState()

	req := httptest.NewRequest(http.MethodGet, "/monitors", nil)
	rec := httptest.NewRecorder()

	listMonitorsHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected %d, got %d", http.StatusOK, rec.Code)
	}

	header := rec.Header().Get("Content-Type")

	if header != "application/json" {
		t.Errorf("expected %s, got %s", "application/json", header)
	}

	var response []Monitor
	err := json.NewDecoder(rec.Body).Decode(&response)

	if err != nil {
		t.Fatalf("Fail to decode response: %v", err)
	}

	if response == nil {
		t.Error("expected an empty slice, got nil")
	}

	if len(response) != 0 {
		t.Errorf("Expected %d, got %d", 0, len(response))
	}
}

func TestListMonitorsWithData(t *testing.T) {
	resetState()

	mu.Lock()

	monitors = []Monitor{
		{
			ID:       1,
			Name:     "GitHub",
			URL:      "https://github.com",
			Interval: 60,
			Status:   "pending",
		},
		{
			ID:       2,
			Name:     "Google",
			URL:      "https://google.com",
			Interval: 30,
			Status:   "pending",
		},
	}

	nextID = 3

	mu.Unlock()

	req := httptest.NewRequest(http.MethodGet, "/monitors", nil)
	rec := httptest.NewRecorder()

	listMonitorsHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected %d, got %d", http.StatusOK, rec.Code)
	}

	header := rec.Header().Get("Content-Type")

	if header != "application/json" {
		t.Errorf("expected %s, got %s", "application/json", header)
	}

	var response []Monitor

	err := json.NewDecoder(rec.Body).Decode(&response)
	if err != nil {
		t.Fatalf("Fail to decode response: %v", err)
	}

	if len(response) != 2 {
		t.Fatalf("Expected %d, got %d", 2, len(response))
	}

	if response[0].ID != 1 {
		t.Errorf("expected %d, got %d", 1, response[0].ID)
	}

	if response[0].Name != "GitHub" {
		t.Errorf("expected %s, got %s", "GitHub", response[0].Name)
	}

	if response[1].ID != 2 {
		t.Errorf("Expected %d, got %d", 2, response[1].ID)
	}

	if response[1].Name != "Google" {
		t.Errorf("Expected %s, got %s", "Google", response[1].Name)
	}
}

func TestGetMonitorByID(t *testing.T) {
	resetState()

	mu.Lock()

	monitors = []Monitor{
		{
			ID:       1,
			Name:     "GitHub",
			URL:      "https://github.com",
			Interval: 60,
			Status:   "pending",
		},
		{
			ID:       2,
			Name:     "Google",
			URL:      "https://google.com",
			Interval: 30,
			Status:   "pending",
		},
	}

	nextID = 3

	mu.Unlock()

	req := httptest.NewRequest(http.MethodGet, "/monitors/2", nil)
	req.SetPathValue("id", "2")

	rec := httptest.NewRecorder()

	getMonitorHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected %d, got %d", http.StatusOK, rec.Code)
	}

	header := rec.Header().Get("Content-Type")

	if header != "application/json" {
		t.Errorf("expected %s, got %s", "application/json", header)
	}

	var response Monitor

	err := json.NewDecoder(rec.Body).Decode(&response)
	if err != nil {
		t.Fatalf("Fail to decode response: %v", err)
	}

	if response.ID != 2 {
		t.Errorf("Expected %d, got %d", 2, response.ID)
	}

	if response.Name != "Google" {
		t.Errorf("Expected %s, got %s", "Google", response.Name)
	}

	if response.URL != "https://google.com" {
		t.Errorf("Expected %s, got %s", "https://google.com", response.URL)
	}

	if response.Interval != 30 {
		t.Errorf("Expected %d, got %d", 30, response.Interval)
	}

	if response.Status != "pending" {
		t.Errorf("Expected %s, got %s", "pending", response.Status)
	}

}

func TestGetMonitorValidation(t *testing.T) {
	tests := []struct {
		name         string
		id           string
		expectedCode int
	}{
		{
			name:         "Monitor not found",
			id:           "99",
			expectedCode: http.StatusNotFound,
		},
		{
			name:         "Non-numeric ID",
			id:           "abc",
			expectedCode: http.StatusBadRequest,
		},
		{
			name:         "Zero ID",
			id:           "0",
			expectedCode: http.StatusBadRequest,
		},
		{
			name:         "Negative ID",
			id:           "-1",
			expectedCode: http.StatusBadRequest,
		},
		{
			name:         "Decimal ID",
			id:           "1.5",
			expectedCode: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetState()

			req := httptest.NewRequest(http.MethodGet, "/monitors/"+tt.id, nil)
			req.SetPathValue("id", tt.id)

			rec := httptest.NewRecorder()

			getMonitorHandler(rec, req)

			if rec.Code != tt.expectedCode {
				t.Errorf("Expected %d, got %d", tt.expectedCode, rec.Code)
			}

		})
	}
}

func TestDeleteMonitorHandler(t *testing.T) {
	tests := []struct {
		name          string
		id            string
		expectedCode  int
		expectedCount int
	}{
		{
			name:          "Successful deletion",
			id:            "1",
			expectedCode:  http.StatusNoContent,
			expectedCount: 1,
		},
		{
			name:          "Non-existent ID",
			id:            "99",
			expectedCode:  http.StatusNotFound,
			expectedCount: 2,
		},
		{
			name:          "Non-numeric ID",
			id:            "abc",
			expectedCode:  http.StatusBadRequest,
			expectedCount: 2,
		},
		{
			name:          "Zero ID",
			id:            "0",
			expectedCode:  http.StatusBadRequest,
			expectedCount: 2,
		},
		{
			name:          "Negative ID",
			id:            "-1",
			expectedCode:  http.StatusBadRequest,
			expectedCount: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetState()
			mu.Lock()

			monitors = []Monitor{
				{
					ID:       1,
					Name:     "GitHub",
					URL:      "https://github.com",
					Interval: 60,
					Status:   "pending",
				},
				{
					ID:       2,
					Name:     "Google",
					URL:      "https://google.com",
					Interval: 30,
					Status:   "pending",
				},
			}

			nextID = 3

			mu.Unlock()
			req := httptest.NewRequest(http.MethodDelete, "/monitors/"+tt.id, nil)
			req.SetPathValue("id", tt.id)

			rec := httptest.NewRecorder()

			deleteMonitorHandler(rec, req)

			if rec.Code != tt.expectedCode {
				t.Errorf("Expected %d, got %d", tt.expectedCode, rec.Code)
			}

			if tt.expectedCode == http.StatusNoContent {
				if rec.Body.Len() != 0 {
					t.Error("expected an empty response body")
				}
			}

			mu.RLock()

			remaining := append([]Monitor{}, monitors...)
			currentNextID := nextID

			mu.RUnlock()

			if len(remaining) != tt.expectedCount {
				t.Fatalf("Expected %d, got %d", tt.expectedCount, len(remaining))
			}

			if currentNextID != 3 {
				t.Errorf("Expected %d, got %d", 3, currentNextID)
			}

			if tt.expectedCode == http.StatusNoContent {
				if remaining[0].ID != 2 {
					t.Errorf("Expected ID %d, got %d", 2, remaining[0].ID)
				}
			} else {
				if remaining[0].ID != 1 {
					t.Errorf("Expected ID %d, got %d", 1, remaining[0].ID)
				}

				if remaining[1].ID != 2 {
					t.Errorf("Expected ID %d, got %d", 2, remaining[1].ID)
				}
			}

		})
	}
}

func TestConcurrentMonitorCreation(t *testing.T) {
	resetState()

	var wg sync.WaitGroup

	const totalRequests = 100

	for i := 0; i < totalRequests; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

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
				t.Errorf("Expected %d, got %d", http.StatusCreated, rec.Code)
			}

		}()
	}

	wg.Wait()

	mu.RLock()

	storedMonitors := append([]Monitor{}, monitors...)
	currentNextID := nextID

	mu.RUnlock()

	if len(storedMonitors) != totalRequests {
		t.Errorf("Expected %d, got %d", totalRequests, len(storedMonitors))
	}

	if currentNextID != totalRequests+1 {
		t.Errorf("Expected %d, got %d", totalRequests+1, currentNextID)
	}

	seenIDs := make(map[int]bool)

	for _, monitor := range storedMonitors {
		if seenIDs[monitor.ID] {
			t.Errorf("Duplicate ID: %d", monitor.ID)
		}

		seenIDs[monitor.ID] = true

		if monitor.ID < 1 || monitor.ID > totalRequests {
			t.Errorf("Invalid ID: %d", monitor.ID)
		}
	}

}

func TestConcurrentReadWrite(t *testing.T) {
	resetState()

	var wg sync.WaitGroup

	const totalRequests = 100

	for i := 0; i < totalRequests; i++ {
		wg.Add(2)

		go func() {
			defer wg.Done()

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
				t.Errorf("Expected %d, got %d", http.StatusCreated, rec.Code)
			}

		}()

		go func() {
			defer wg.Done()

			req := httptest.NewRequest(http.MethodGet, "/monitors", nil)
			rec := httptest.NewRecorder()

			listMonitorsHandler(rec, req)

			if rec.Code != http.StatusOK {
				t.Errorf("expected %d, got %d", http.StatusOK, rec.Code)
			}

			header := rec.Header().Get("Content-Type")

			if header != "application/json" {
				t.Errorf("expected %s, got %s", "application/json", header)
			}

			var response []Monitor
			err := json.NewDecoder(rec.Body).Decode(&response)

			if err != nil {
				t.Errorf("Fail to decode response: %v", err)
				return
			}

			if response == nil {
				t.Error("expected an empty slice, got nil")
			}

		}()
	}

	wg.Wait()

	mu.RLock()

	storedMonitors := append([]Monitor{}, monitors...)
	currentNextID := nextID

	mu.RUnlock()

	if len(storedMonitors) != totalRequests {
		t.Errorf("Expected %d, got %d", totalRequests, len(storedMonitors))
	}

	if currentNextID != totalRequests+1 {
		t.Errorf("Expected %d, got %d", totalRequests+1, currentNextID)
	}
}

func resetState() {
	mu.Lock()

	monitors = []Monitor{}
	nextID = 1

	mu.Unlock()
}
