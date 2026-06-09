package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/open-feature/toggle-shop/backend-go/config"
	"github.com/open-feature/toggle-shop/backend-go/featureflags"
	"github.com/open-feature/toggle-shop/backend-go/handlers"
)

func main() {
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	if err := featureflags.Setup(cfg); err != nil {
		log.Printf("Warning: failed to set up feature flags provider: %v", err)
	}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/api/health", handlers.Health)
	r.Get("/api/products", handlers.ListProducts)
	r.Get("/api/products/{productId}", handlers.GetProduct)
	r.Post("/api/orders", handlers.CreateOrder)
	r.Post("/api/events/track", handlers.TrackEvent)
	r.Post("/api/events/evaluate", handlers.EvaluateEvent)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	go func() {
		log.Printf("Starting toggle-shop Go backend on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutting down server...")
	srv.Shutdown(context.Background())
}
