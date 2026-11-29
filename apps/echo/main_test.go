package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
)

func TestHandleRequestEcho(t *testing.T) {
	tests := []struct {
		name         string
		method       string
		path         string
		body         string
		wantBody     string
		wantEncoding string
	}{
		{"echo root", http.MethodGet, "/echo", "", "", "utf-8"},
		{"echo slash", http.MethodPost, "/echo/", "\x00\xff", "AP8=", "base64"},
		{"nested path", http.MethodPatch, "/echo/one/two", "こんにちは", "こんにちは", "utf-8"},
		{"custom method", "CUSTOM", "/echo/one", "hello", "hello", "utf-8"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := tt.path + "?tag=a&tag=b"
			req := httptest.NewRequest(tt.method, target, strings.NewReader(tt.body))
			req.Host = "echo.example"
			req.Header.Add("X-Test", "first")
			req.Header.Add("X-Test", "second")
			rec := httptest.NewRecorder()

			handleRequest(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}
			if got := rec.Header().Get("Cache-Control"); got != "no-store" {
				t.Errorf("Cache-Control = %q, want no-store", got)
			}

			var got echoedRequest
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			want := echoedRequest{
				Method:       tt.method,
				RequestURI:   target,
				Path:         tt.path,
				Query:        map[string][]string{"tag": {"a", "b"}},
				Protocol:     "HTTP/1.1",
				Host:         "echo.example",
				Headers:      http.Header{"X-Test": {"first", "second"}},
				Body:         tt.wantBody,
				BodyEncoding: tt.wantEncoding,
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("response = %+v, want %+v", got, want)
			}
		})
	}
}

func TestHandleRequestProbes(t *testing.T) {
	for _, path := range []string{"/readiness", "/liveness"} {
		t.Run("GET "+path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handleRequest(rec, httptest.NewRequest(http.MethodGet, path, nil))

			if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
				t.Errorf("response = %d %q, want 200 and an empty body", rec.Code, rec.Body.String())
			}
		})

		t.Run("POST "+path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handleRequest(rec, httptest.NewRequest(http.MethodPost, path, nil))

			if rec.Code != http.StatusMethodNotAllowed {
				t.Errorf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
			}
			if got := rec.Header().Get("Allow"); got != http.MethodGet {
				t.Errorf("Allow = %q, want GET", got)
			}
		})
	}
}

func TestHandleRequestUnknownPath(t *testing.T) {
	rec := httptest.NewRecorder()
	handleRequest(rec, httptest.NewRequest(http.MethodGet, "/echo-other", nil))

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestHandleRequestBodyReadError(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/echo", iotest.ErrReader(errors.New("read failed")))
	handleRequest(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}
