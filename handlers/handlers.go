package handlers

import (
	"encoding/json"
	"net/http"
	"sync"

	"wolf-goat-cabbage/game"
)

var (
	mu    sync.Mutex
	state = game.NewState()
)

type moveRequest struct {
	Carry string `json:"carry"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// GetState returns the current game state.
func GetState(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	writeJSON(w, http.StatusOK, state)
}

// MakeMove processes a move request.
func MakeMove(w http.ResponseWriter, r *http.Request) {
	var req moveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{"invalid request body"})
		return
	}

	mu.Lock()
	defer mu.Unlock()

	ok := state.Move(req.Carry)
	if !ok {
		writeJSON(w, http.StatusBadRequest, errorResponse{"invalid move"})
		return
	}
	writeJSON(w, http.StatusOK, state)
}

// Reset resets the game to the initial state.
func Reset(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	state = game.NewState()
	writeJSON(w, http.StatusOK, state)
}
