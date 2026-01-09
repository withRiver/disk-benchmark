// Package main is the entry point for the disk benchmark server.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"disk-benchmark/internal/api"
	"disk-benchmark/internal/benchmark"
	"disk-benchmark/internal/websocket"

	"github.com/gin-gonic/gin"
)

var (
	port       = flag.Int("port", 8088, "Server port")
	host       = flag.String("host", "0.0.0.0", "Server host")
	staticDir  = flag.String("static", "./frontend/dist", "Static files directory")
	reportsDir = flag.String("reports", "./reports", "Reports output directory")
	debug      = flag.Bool("debug", false, "Enable debug mode")
)

func main() {
	flag.Parse()

	// Set Gin mode
	if *debug {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	// Create reports directory if not exists
	if err := os.MkdirAll(*reportsDir, 0755); err != nil {
		log.Fatalf("Failed to create reports directory: %v", err)
	}

	// Initialize WebSocket hub
	hub := websocket.NewHub()
	go hub.Run()

	// Initialize benchmark manager
	manager := benchmark.NewManager(hub)

	// Setup router
	router := api.SetupRouter(manager, hub, *staticDir, *reportsDir)

	// Create server
	addr := fmt.Sprintf("%s:%d", *host, *port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Printf("Starting disk benchmark server on %s", addr)
		log.Printf("Static files: %s", *staticDir)
		log.Printf("Reports directory: %s", *reportsDir)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
