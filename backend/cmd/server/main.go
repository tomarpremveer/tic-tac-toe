package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/premveer/tic-tac-toe/backend/internal/api/ws"
	"github.com/premveer/tic-tac-toe/backend/internal/config"
	"github.com/premveer/tic-tac-toe/backend/internal/database"
	"github.com/premveer/tic-tac-toe/backend/internal/handlers"
	"github.com/premveer/tic-tac-toe/backend/internal/services"
	"github.com/premveer/tic-tac-toe/backend/internal/stores"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database connection
	db, err := database.New(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	log.Println("Successfully connected to the database")

	// Initialize Stores
	gamesStore := stores.NewGamesStore(db.Pool)

	// Initialize Services
	gamesService := services.NewGameService(gamesStore)

	// Initialize WebSocket Handler
	wsHandler := ws.NewWsHandler()

	// Initialize router
	r := chi.NewRouter()

	// Middlewares
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Health check endpoint
	r.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status": "ok", "database": "connected"}`)
	})

	// WebSocket endpoint
	r.Get("/ws", wsHandler.Handler)

	// Game routes
	handlers.RegisterGamesRoutes(r, gamesService)

	// Custom CORS middleware logic (can be replaced with rs/cors if preferred)
	corsHandler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-User-Id")

		if req.Method == "OPTIONS" {
			return
		}
		r.ServeHTTP(w, req)
	})

	log.Printf("Server starting on port %s", cfg.Server.Port)
	if err := http.ListenAndServe(":"+cfg.Server.Port, corsHandler); err != nil {
		log.Fatal(err)
	}
}
