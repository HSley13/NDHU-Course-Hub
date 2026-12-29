// Entry point for the NDHU Student Hub backend.
//
// What happens on startup:
//  1. Load config from environment variables (or .env file)
//  2. Connect to PostgreSQL and verify the connection
//  3. Build the chi router with all routes and middleware
//  4. Start the HTTP server with graceful shutdown
//
// Graceful shutdown:
//
//	When the process receives SIGINT or SIGTERM (e.g., Ctrl+C or
//	Docker stop), it stops accepting new connections, waits for
//	in-flight requests to finish (up to 10 seconds), then exits.
//	This prevents dropped requests during deploys or restarts.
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
	// Step 1: Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("FATAL: invalid configuration: %v", err)
	}
	if cfg.Env == "production" && cfg.JWTSecret == config.DefaultJWTSecret {
		log.Fatal("FATAL: JWT_SECRET must be set in production")
	}
	log.Printf("Starting NDHU Student Hub on port %s", cfg.Port)

	// Step 2: Connect to PostgreSQL
	//
	// cfg.DB.DSN() builds the connection string from individual env vars.
	// The database.Connect function creates a connection pool and pings
	// the DB to make sure it's reachable.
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

	// Step 3: Build the router
	//
	// router.New() wires every handler to its route and applies
	// middleware (CORS, rate limiting, JWT auth).
	r := router.New(pool, cfg, store)

	// Step 4: Start the HTTP server
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
		// Uploads and video streaming extend these per request
		// (see handler/media.go)
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Run the server in a goroutine so we can listen for shutdown signals
	go func() {
		log.Printf("Server listening on http://localhost:%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("FATAL: server error: %v", err)
		}
	}()

	// ---- Graceful shutdown ----
	//
	// Wait for SIGINT (Ctrl+C) or SIGTERM (Docker stop).
	// When received, give in-flight requests 10 seconds to finish.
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
