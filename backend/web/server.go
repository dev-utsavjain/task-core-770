package web

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"project/config"
	"project/db"
	"project/handlers"
	"project/middleware"
)

func StartServer() {
	config.LoadConfig()
	db.InitDB()

	server := createServer()
	runServer(server)
}

func createServer() *http.Server {
	mux := http.NewServeMux()

	// API routes
	mux.HandleFunc("/api/health", handlers.HealthCheck)

	// SPA handler
	mux.HandleFunc("/", spaHandler)

	return &http.Server{
		Addr:         ":" + config.Cfg.Port,
		Handler:      middleware.Chain(mux),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
}

func spaHandler(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		http.NotFound(w, r)
		return
	}

	// Try to serve static file
	path := strings.TrimPrefix(r.URL.Path, "/")
	if path == "" || strings.Contains(path, ".") == false {
		path = "index.html"
	}

	// Check if file exists
	if _, err := os.Stat("dist/" + path); os.IsNotExist(err) {
		// Fallback to index.html
		path = "index.html"
	}

	http.ServeFile(w, r, "dist/"+path)
}

func runServer(server *http.Server) {
	go func() {
		fmt.Printf("Server starting on port %s...\n", config.Cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server failed to start:", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server stopped")
}
