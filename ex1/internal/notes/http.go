package notes

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type createRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type handler struct {
	store *Store
}

func NewHandler(store *Store) http.Handler {
	h := &handler{store: store}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /notes", h.create)
	mux.HandleFunc("GET /notes", h.list)
	mux.HandleFunc("GET /notes/{id}", h.getByID)

	return mux
}

func (h *handler) getByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid ID")
		return
	}

	result, ok := h.store.GetByID(id)

	if !ok {
		writeError(w, http.StatusNotFound, "ID not found")
		return
	}

	writeJSON(w, http.StatusAccepted, result)

}

func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	title := r.URL.Query().Get("title")

	writeJSON(w, http.StatusAccepted, h.store.List(title))
}

func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	var req createRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if strings.TrimSpace(req.Title) == "" {
		writeError(w, http.StatusBadRequest, "Title required")
		return
	}

	writeJSON(w, http.StatusCreated, h.store.Create(CreateParams{Title: req.Title, Description: req.Description}))

}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
