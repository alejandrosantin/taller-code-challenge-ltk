package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"taller-code-challenge-ltk/business/domain"
	"taller-code-challenge-ltk/infrastructure/database"
	"taller-code-challenge-ltk/infrastructure/handlers/mocks"
)

func TestCreate(t *testing.T) {
	tests := []struct {
		name           string
		body           interface{}
		usecaseEvent   *domain.Event
		usecaseErr     error
		expectedStatus int
	}{
		{
			name: "success",
			body: map[string]interface{}{
				"title":       "Test Event",
				"description": "Test",
				"start_time":  time.Now().Add(1 * time.Hour).Format(time.RFC3339),
				"end_time":    time.Now().Add(2 * time.Hour).Format(time.RFC3339),
			},
			usecaseEvent: &domain.Event{
				ID:    "test-uuid",
				Title: "Test Event",
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "invalid json",
			body:           "invalid",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "validation error - empty title",
			body: map[string]interface{}{
				"title":      "",
				"start_time": time.Now().Add(1 * time.Hour).Format(time.RFC3339),
				"end_time":   time.Now().Add(2 * time.Hour).Format(time.RFC3339),
			},
			usecaseErr:     domain.ErrTitleRequired,
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUsecase := &mocks.MockEventsUsecase{
				CreateFunc: func(ctx context.Context, req *domain.CreateEventRequest) (*domain.Event, error) {
					return tt.usecaseEvent, tt.usecaseErr
				},
			}
			handler := NewEventsHandler(mockUsecase)

			var body []byte
			if str, ok := tt.body.(string); ok {
				body = []byte(str)
			} else {
				body, _ = json.Marshal(tt.body)
			}

			req := httptest.NewRequest(http.MethodPost, "/events", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			handler.Create(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}

func TestGetAll(t *testing.T) {
	events := []*domain.Event{
		{ID: "1", Title: "Event 1"},
		{ID: "2", Title: "Event 2"},
	}

	mockUsecase := &mocks.MockEventsUsecase{
		GetAllFunc: func(ctx context.Context) ([]*domain.Event, error) {
			return events, nil
		},
	}
	handler := NewEventsHandler(mockUsecase)

	req := httptest.NewRequest(http.MethodGet, "/events", nil)
	w := httptest.NewRecorder()

	handler.GetAll(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var result []*domain.Event
	json.Unmarshal(w.Body.Bytes(), &result)

	if len(result) != 2 {
		t.Errorf("expected 2 events, got %d", len(result))
	}
}

func TestGetByID(t *testing.T) {
	tests := []struct {
		name           string
		eventID        string
		usecaseEvent   *domain.Event
		usecaseErr     error
		expectedStatus int
	}{
		{
			name:    "success",
			eventID: "test-uuid",
			usecaseEvent: &domain.Event{
				ID:    "test-uuid",
				Title: "Test Event",
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "not found",
			eventID:        "unknown-uuid",
			usecaseErr:     database.ErrNotFound,
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUsecase := &mocks.MockEventsUsecase{
				GetByIDFunc: func(ctx context.Context, id string) (*domain.Event, error) {
					return tt.usecaseEvent, tt.usecaseErr
				},
			}
			handler := NewEventsHandler(mockUsecase)

			req := httptest.NewRequest(http.MethodGet, "/events/"+tt.eventID, nil)
			w := httptest.NewRecorder()

			handler.GetByID(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}
