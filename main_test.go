package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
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
		t.Errorf("expected status %q, got %q", "uptime-api", response.Status)
	}

	if response.Version != "0.1.0" {
		t.Errorf("expected status %q, got %q", "0.1.0", response.Status)
	}
}
