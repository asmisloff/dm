// Package server wires the HTTP routes: the JSON API and the embedded frontend.
package server

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"dm/internal/quiz"
	"dm/web"
)

// New returns the HTTP handler for the quiz q.
func New(q *quiz.Quiz) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/state", getState(q))
	mux.HandleFunc("POST /api/answer", answer(q))
	mux.Handle("GET /", http.FileServerFS(web.Dist))
	return logRequests(mux)
}

func getState(q *quiz.Quiz) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, q.State())
	}
}

func answer(q *quiz.Quiz) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Answer string `json:"answer"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON body", http.StatusBadRequest)
			return
		}

		state, correct := q.Check(req.Answer)
		resp := struct {
			Correct bool     `json:"correct"`
			HasMore bool     `json:"hasMore"`
			Solved  []string `json:"solved"`
		}{Correct: correct, HasMore: state.HasMore, Solved: state.Solved}
		writeJSON(w, http.StatusOK, resp)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		slog.Info("request", "method", r.Method, "path", r.URL.Path, "dur", time.Since(start))
	})
}
