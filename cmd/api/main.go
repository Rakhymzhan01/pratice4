package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"movie-api/internal/db"
	"movie-api/internal/handlers"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq" // PostgreSQL driver
)

func main() {
	// Use fmt to print startup message
	fmt.Println("Starting Movie API Server...")

	// Database connection - uses database/sql
	database := db.InitDB()
	defer func() {
		if err := database.Close(); err != nil {
			fmt.Printf("Error closing database: %v\n", err)
		}
	}()

	// Test database connection - uses database/sql
	if err := database.Ping(); err != nil {
		fmt.Printf("Database ping failed: %v\n", err)
	} else {
		fmt.Println("Database connection successful")
	}

	// Create router
	router := mux.NewRouter()

	// Movie routes
	router.HandleFunc("/movies", handlers.GetMovies(database)).Methods("GET")
	router.HandleFunc("/movies", handlers.CreateMovie(database)).Methods("POST")
	router.HandleFunc("/movies/{id}", handlers.GetMovie(database)).Methods("GET")
	router.HandleFunc("/movies/{id}", handlers.UpdateMovie(database)).Methods("PUT")
	router.HandleFunc("/movies/{id}", handlers.DeleteMovie(database)).Methods("DELETE")

	// Health check
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if err := database.Ping(); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			fmt.Fprintf(w, "Database unhealthy: %v", err)
			return
		}
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "OK")
	}).Methods("GET")

	// Server configuration
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown setup
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		fmt.Printf("Server is running on port %s\n", port)
		fmt.Println("Press Ctrl+C to stop")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	<-stop
	fmt.Println("\nShutting down gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		fmt.Printf("Server forced to shutdown: %v\n", err)
	}

	fmt.Println("Server stopped")
}
