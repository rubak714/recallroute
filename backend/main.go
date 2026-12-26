// RecallRoute turns notes into flashcards and sends every question to the
// smallest model that can answer it.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rubak714/recallroute/backend/internal/api"
	"github.com/rubak714/recallroute/backend/internal/llm"
	"github.com/rubak714/recallroute/backend/internal/router"
	"github.com/rubak714/recallroute/backend/internal/store"
)

func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	models, err := llm.LoadModels(env("MODELS_FILE", "models/demo.json"))
	if err != nil {
		return err
	}
	for _, m := range models {
		log.Printf("tier %d: %s", m.Tier, m.Name)
	}
	db, err := store.Open(ctx, env("DATABASE_URL", "postgres://recallroute:recallroute@localhost:5432/recallroute"))
	if err != nil {
		return err
	}
	defer db.Close()

	a := &api.API{Store: db, Router: router.New(models), Now: time.Now}
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir(env("WEB_DIR", "../app/build/web"))))
	mux.Handle("/v1/", a.Handler())
	mux.Handle("/healthz", a.Handler())

	// There is no write timeout, because a local model may think for minutes.
	// Every call to a model has its own limit instead.
	srv := &http.Server{Addr: env("ADDR", "127.0.0.1:8080"), Handler: mux, ReadTimeout: 15 * time.Second}
	go func() {
		<-ctx.Done()
		wait, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(wait)
	}()
	log.Printf("open http://%s", srv.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
