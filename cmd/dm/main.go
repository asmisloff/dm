// Command dm runs the quiz HTTP server with the frontend embedded in the binary.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"dm/internal/quiz"
	"dm/internal/server"
)

func main() {
	var (
		addr    = flag.String("addr", ":8080", "HTTP listen address")
		answers = flag.String("answers", "answers.json", "path to the JSON file with the correct answers")
	)
	flag.Parse()

	q, err := quiz.Load(*answers)
	if err != nil {
		log.Fatalf("load answers: %v", err)
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           server.New(q),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Ctrl+C on Windows, SIGTERM from systemd on Linux.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serveErr := make(chan error, 1)
	go func() {
		slog.Info("listening", "addr", *addr)
		serveErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("serve: %v", err)
		}
	case <-ctx.Done():
		slog.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Fatalf("shutdown: %v", err)
		}
	}
}
