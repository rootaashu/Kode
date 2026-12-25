
package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/rootaashu/Kode/internal/review"
)

type ReviewRequest struct {
	Code     string `json:"code"`
	Language string `json:"language"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{
			Error: "Method not allowed",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "healthy",
		"name":    "kode-api",
		"version": "0.1.0",
	})
}

func ReviewHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{
			Error: "Method not allowed",
		})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 100*1024)

	var req ReviewRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		var maxBytesErr *http.MaxBytesError

		if errors.As(err, &maxBytesErr) {
			writeJSON(w, http.StatusRequestEntityTooLarge, ErrorResponse{
				Error: "Request body too large",
			})
			return
		}

		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "Invalid JSON request",
		})
		return
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "Request must contain exactly one JSON object",
		})
		return
	}

	req.Code = strings.TrimSpace(req.Code)
	req.Language = strings.ToLower(strings.TrimSpace(req.Language))

	if req.Code == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "Code cannot be empty",
		})
		return
	}

	allowedLanguages := map[string]bool{
		"c":          true,
		"cpp":        true,
		"go":         true,
		"python":     true,
		"javascript": true,
		"rust":       true,
	}

	if !allowedLanguages[req.Language] {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "Unsupported language",
		})
		return
	}

	result := review.Analyze(req.Code, req.Language)

	writeJSON(w, http.StatusOK, result)
}

