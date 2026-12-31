// Command server runs the NDHU Student Hub API. On SIGINT or SIGTERM
// (Ctrl+C, docker stop) it stops accepting connections and gives requests
// in flight up to 10 seconds to finish.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/HSley13/ndhu-student-hub/internal/config"
	"github.com/HSley13/ndhu-student-hub/internal/database"
	"github.com/HSley13/ndhu-student-hub/internal/router"
	"github.com/HSley13/ndhu-student-hub/internal/storage"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("FATAL: invalid configuration: %v", err)
	}
	if cfg.Env == "production" && cfg.JWTSecret == config.DefaultJWTSecret {
		log.Fatal("FATAL: JWT_SECRET must be set in production")
	}
	log.Printf("Starting NDHU Student Hub on port %s", cfg.Port)

	pool, err := database.Connect(cfg.DB.DSN())
	if err != nil {
		log.Fatalf("FATAL: cannot connect to database: %v", err)
	}
	defer pool.Close()
	log.Println("Connected to PostgreSQL")

	// Uploaded photos and videos live on disk, outside the database
	store, err := storage.NewDisk(cfg.UploadDir)
	if err != nil {
		log.Fatalf("FATAL: %v", err)
	}

	r := router.New(pool, cfg, store)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
		// Uploads and video streaming extend these per request
		// (see handler/media.go)
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("Server listening on http://localhost:%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("FATAL: server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	log.Printf("Received %s — shutting down gracefully", sig)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("FATAL: forced shutdown: %v", err)
	}

	log.Println("Server stopped cleanly")
}
