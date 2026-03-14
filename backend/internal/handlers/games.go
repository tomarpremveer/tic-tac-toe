package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/premveer/tic-tac-toe/backend/internal/services"
)

type contextKey string

const userIDKey contextKey = "userId"


type GameHandler struct {
	gameService *services.GamesService
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func NewGameHandler(service *services.GamesService) *GameHandler {
	return &GameHandler{
		gameService: service,
	}
}

func (h *GameHandler) GetGameByID(w http.ResponseWriter, r *http.Request) {
	gameID := chi.URLParam(r, "gameId")

	w.Header().Set("Content-Type", "application/json")

	if gameID == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Game ID is required"})
		return
	}

	game, err := h.gameService.GetGameByID(r.Context(), gameID)
	if err != nil {
		// Check if it's a "not found" error
		if strings.Contains(err.Error(), "not found") {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
		} else {
			log.Printf("Error fetching game %s: %v", gameID, err)
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "Failed to fetch game"})
		}
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(game)
}

func (h *GameHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	if userID == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "User not authenticated"})
		return
	}

	games, err := h.gameService.List(r.Context(), userID)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Failed to fetch games"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(games)
}


func (h *GameHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	if userID == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "User not authenticated"})
		return
	}

	game, err := h.gameService.Create(r.Context(), userID)
	if err != nil {
		log.Printf("Error creating game: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Failed to create game"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(game)
}


func RegisterGamesRoutes(router chi.Router, gamesService *services.GamesService) {
	handlers := NewGameHandler(gamesService)

	router.Get("/games", handlers.List)
	router.Post("/games", handlers.Create)
	router.Get("/games/{gameId}", handlers.GetGameByID)
}

func getUserID(r *http.Request) string {
	userID := r.Header.Get("X-User-Id")
	if userID != "" {
		return userID
	}
	if userID, ok := r.Context().Value(userIDKey).(string); ok {
		return userID
	}
	return ""
}