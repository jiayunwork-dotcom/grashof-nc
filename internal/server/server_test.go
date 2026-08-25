package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func postJSON(t *testing.T, path string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	data, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(data))
	rec := httptest.NewRecorder()
	Routes().ServeHTTP(rec, req)
	return rec
}

func TestRaEndpoint(t *testing.T) {
	rec := postJSON(t, "/api/ra", map[string]interface{}{
		"H": 2, "T_w": 313.15, "T_inf": 293.15,
		"nu": 1.568e-5, "alpha": 2.22e-5, "k": 0.02624,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestNuEndpoint(t *testing.T) {
	rec := postJSON(t, "/api/nu", map[string]interface{}{
		"H": 2, "T_w": 313.15, "T_inf": 293.15,
		"nu": 1.568e-5, "alpha": 2.22e-5, "k": 0.02624,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestInvalidReturns400(t *testing.T) {
	rec := postJSON(t, "/api/ra", map[string]interface{}{
		"H": 0, "T_w": 313.15, "T_inf": 293.15,
		"nu": 1.568e-5, "alpha": 2.22e-5, "k": 0.02624,
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d", rec.Code)
	}
}

func TestHealthEndpoint(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/ra", nil)
	rec := httptest.NewRecorder()
	Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status=%d", rec.Code)
	}
}
