package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func doRequest(t *testing.T, handler http.HandlerFunc, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	handler(rec, req)
	return rec
}

func TestIndex(t *testing.T) {
	rec := doRequest(t, index, "/")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(rec.Body.String(), "Hello from Go") {
		t.Errorf("body missing title: %q", rec.Body.String())
	}
}

func TestIndexUnknownPath(t *testing.T) {
	rec := doRequest(t, index, "/does-not-exist")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestHealth(t *testing.T) {
	rec := doRequest(t, health, "/healthz")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != "ok" {
		t.Errorf("body = %q, want %q", got, "ok")
	}
}

func TestCurrentTime(t *testing.T) {
	rec := doRequest(t, currentTime, "/time")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var body map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if _, ok := body["time"]; !ok {
		t.Errorf("missing %q key in %v", "time", body)
	}
	if _, ok := body["unix"]; !ok {
		t.Errorf("missing %q key in %v", "unix", body)
	}
}

func TestQuote(t *testing.T) {
	rec := doRequest(t, quote, "/quote")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var body struct {
		Quote string `json:"quote"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	found := false
	for _, q := range quotes {
		if q == body.Quote {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("quote %q is not one of the known quotes", body.Quote)
	}
}

func TestEcho(t *testing.T) {
	tests := []struct {
		name string
		path string
		want string
	}{
		{"with name", "/echo?name=Terra", "hello, Terra"},
		{"default", "/echo", "hello, world"},
		{"empty name", "/echo?name=", "hello, world"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := doRequest(t, echo, tt.path)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
			}

			var body struct {
				Message string `json:"message"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("invalid JSON: %v", err)
			}
			if body.Message != tt.want {
				t.Errorf("message = %q, want %q", body.Message, tt.want)
			}
		})
	}
}
