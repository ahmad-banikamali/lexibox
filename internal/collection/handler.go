package collection

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{
		svc: svc,
	}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var collection Collection
	if err := json.NewDecoder(r.Body).Decode(&collection); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	create, err := h.svc.Create(r.Context(), collection)
	if err != nil {
		writeError(w, mapToHttpCode(err), mapToHttpErrorMessage(err))
		return
	}
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(create); err != nil {
		log.Printf("failed to encode response: %v", err)
		return
	}
}

func mapToHttpCode(err error) int {
	switch {
	case errors.Is(err, ErrInvalidCollectionLearningMethod),
		errors.Is(err, ErrInvalidCollectionTitle):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

func mapToHttpErrorMessage(err error) string {
	switch {
	case errors.Is(err, ErrInvalidCollectionLearningMethod):
		return "invalid collection learning method"
	case errors.Is(err, ErrInvalidCollectionTitle):
		return "invalid collection title"
	default:
		return "unknown error"
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}
