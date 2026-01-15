package estate

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/google/uuid"
)

func CreateEstate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Width  int `json:"width"`
		Length int `json:"length"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil ||
		req.Width <= 0 || req.Length <= 0 ||
		req.Width > 50000 || req.Length > 50000 {
		http.Error(w, "invalid input", http.StatusBadRequest)
		return
	}

	id := uuid.New().String()

	EstateVault.Lock()
	EstateVault.data[id] = &Estate{
		ID:     id,
		Width:  req.Width,
		Length: req.Length,
		Trees:  make(map[string]int),
	}
	EstateVault.Unlock()

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"id": id})
}

func AddTree(w http.ResponseWriter, r *http.Request, estateID string) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		X      int `json:"x"`
		Y      int `json:"y"`
		Height int `json:"height"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil ||
		req.X <= 0 || req.Y <= 0 || req.Height <= 0 ||
		req.Height > 30 {
		http.Error(w, "invalid input", http.StatusBadRequest)
		return
	}

	EstateVault.Lock()
	defer EstateVault.Unlock()

	estate, ok := EstateVault.data[estateID]
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if req.X > estate.Width || req.Y > estate.Length {
		http.Error(w, "coordinate out of bound", http.StatusBadRequest)
		return
	}

	key := fmt.Sprintf("%d:%d", req.X, req.Y)
	if _, exists := estate.Trees[key]; exists {
		http.Error(w, "plot already has tree", http.StatusBadRequest)
		return
	}

	estate.Trees[key] = req.Height

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"id": uuid.New().String(),
	})
}
