package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"taller-code-challenge-ltk/business/domain"
	"taller-code-challenge-ltk/business/usecase"
	"taller-code-challenge-ltk/infrastructure/database"
)

type EventsHandler interface {
	Create(w http.ResponseWriter, r *http.Request)
	GetAll(w http.ResponseWriter, r *http.Request)
	GetByID(w http.ResponseWriter, r *http.Request)
}

type eventsHandler struct {
	usecase usecase.EventsUsecase
}

// Create creates a new event.
//
// If the request body contains invalid JSON, a 400 response will be returned with the message "invalid JSON payload".
// If the event title is empty, a 400 response will be returned with the message "title is required".
// If the event title is too long, a 400 response will be returned with the message "title must be 100 characters or less".
// If the event start time is after the end time, a 400 response will be returned with the message "start_time must be before end_time".
// If an unexpected error occurs, a 500 response will be returned with the message "failed to create event".
//
// The response will contain the created event in JSON format.
func (h *eventsHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	event, err := h.usecase.Create(r.Context(), &req)
	if err != nil {
		if errors.Is(err, domain.ErrTitleRequired) ||
			errors.Is(err, domain.ErrTitleTooLong) ||
			errors.Is(err, domain.ErrInvalidTimeRange) {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to create event")
		return
	}

	respondJSON(w, http.StatusCreated, event)
}

// GetAll retrieves all events.
//
// If an unexpected error occurs, a 500 response will be returned with the message "failed to retrieve events".
// If no events are found, an empty array will be returned.
//
// The response will contain the events in JSON format.
func (h *eventsHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	events, err := h.usecase.GetAll(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to retrieve events")
		return
	}

	if events == nil {
		events = []*domain.Event{}
	}

	respondJSON(w, http.StatusOK, events)
}

// GetByID retrieves an event by its ID.
//
// If the "id" path parameter is not provided, it will be extracted from the URL path.
// If the event is not found, a 404 response will be returned with the message "event not found".
// If an unexpected error occurs, a 500 response will be returned with the message "failed to retrieve event".
//
// The response will contain the event in JSON format.
//
func (h *eventsHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		id = extractIDFromPath(r.URL.Path)
	}
	if id == "" {
		respondError(w, http.StatusBadRequest, "missing event ID")
		return
	}

	event, err := h.usecase.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			respondError(w, http.StatusNotFound, "event not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to retrieve event")
		return
	}

	respondJSON(w, http.StatusOK, event)
}

func NewEventsHandler(uc usecase.EventsUsecase) EventsHandler {
	return &eventsHandler{usecase: uc}
}

func extractIDFromPath(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) >= 2 {
		return parts[len(parts)-1]
	}
	return ""
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}
