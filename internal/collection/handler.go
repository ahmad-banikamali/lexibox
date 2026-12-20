package collection

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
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
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(create); err != nil {
		log.Printf("failed to encode response: %v", err)
		return
	}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userID := 1
	collections, e := h.svc.List(r.Context(), int64(userID))
	if e != nil {
		writeError(w, e)
		return
	}
	w.WriteHeader(http.StatusOK)
	e = json.NewEncoder(w).Encode(collections)
	if e != nil {
		log.Print(e)
		return
	}
}

var ErrInvalidCollectionID = errors.New("invalid collection ID")

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userID := int64(1)
	id := r.PathValue("id")
	i, err := strconv.ParseInt(id, 10, 64)
	if err != nil || i < 1 {
		writeError(w, ErrInvalidCollectionID)
		return
	}
	c, err := h.svc.GetByID(r.Context(), userID, i)
	if err != nil {
		writeError(w, err)
		return
	}
	if err := json.NewEncoder(w).Encode(c); err != nil {
		log.Printf("failed to encode response: %v", err)
		return
	}
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userID := int64(1)
	id := r.PathValue("id")
	i, err := strconv.ParseInt(id, 10, 64)
	if err != nil || i < 1 {
		writeError(w, ErrInvalidCollectionID)
		return
	}
	upc := UpdateCollectionRequest{}
	if err := json.NewDecoder(r.Body).Decode(&upc); err != nil {
		writeError(w, err)
		return
	}
	err = h.svc.Update(r.Context(), upc, i, userID)
	if err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := int64(1)
	id := r.PathValue("id")
	i, err := strconv.ParseInt(id, 10, 64)
	if err != nil || i < 1 {
		writeError(w, ErrInvalidCollectionID)
		return
	}
	err = h.svc.Delete(r.Context(), userID, i)
	if err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func mapToHttpCode(err error) int {
	switch {
	case
		errors.Is(err, ErrInvalidCollectionLearningMethod),
		errors.Is(err, ErrInvalidCollectionID),
		errors.Is(err, ErrInvalidCollectionTitle):
		errors.Is(err, ErrNoFieldToUpdate)
		return http.StatusBadRequest
	case errors.Is(err, ErrCollectionNotFound):
		return http.StatusNotFound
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
	case errors.Is(err, ErrInvalidCollectionID):
		return "invalid collection ID"
	case errors.Is(err, ErrCollectionNotFound):
		return "collection not found"
	case errors.Is(err, ErrNoFieldToUpdate):
		return "no field to update"
	default:
		return "unknown error"
	}
}

func writeError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(mapToHttpCode(err))
	_ = json.NewEncoder(w).Encode(map[string]string{
		"error": mapToHttpErrorMessage(err),
	})
}
