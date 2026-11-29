package main

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

type echoedRequest struct {
	Method       string              `json:"method"`
	RequestURI   string              `json:"request_uri"`
	Path         string              `json:"path"`
	Query        map[string][]string `json:"query"`
	Protocol     string              `json:"protocol"`
	Host         string              `json:"host"`
	Headers      http.Header         `json:"headers"`
	Body         string              `json:"body"`
	BodyEncoding string              `json:"body_encoding"`
}

func handleRequest(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/readiness" || r.URL.Path == "/liveness":
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		w.WriteHeader(http.StatusOK)
	case r.URL.Path == "/echo" || strings.HasPrefix(r.URL.Path, "/echo/"):
		echoRequest(w, r)
	default:
		http.NotFound(w, r)
	}
}

func echoRequest(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Could not read request body", http.StatusBadRequest)
		return
	}

	result := echoedRequest{
		Method:       r.Method,
		RequestURI:   r.RequestURI,
		Path:         r.URL.Path,
		Query:        r.URL.Query(),
		Protocol:     r.Proto,
		Host:         r.Host,
		Headers:      r.Header,
		BodyEncoding: "utf-8",
	}
	if utf8.Valid(body) {
		result.Body = string(body)
	} else {
		result.Body = base64.StdEncoding.EncodeToString(body)
		result.BodyEncoding = "base64"
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		log.Printf("write echo response: %v", err)
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:              net.JoinHostPort("", port),
		Handler:           http.HandlerFunc(handleRequest),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("listening on %s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
