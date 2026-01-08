package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"taller-code-challenge-ltk/business/domain"
	"taller-code-challenge-ltk/business/usecase/mocks"
)

func TestCreateEvent(t *testing.T) {
	tests := []struct {
		name    string
		req     *domain.CreateEventRequest
		repoErr error
		wantErr error
	}{
		{
			name: "success",
			req: &domain.CreateEventRequest{
				Title:       "Test Event",
				Description: "Test Description",
				StartTime:   time.Now().Add(1 * time.Hour),
				EndTime:     time.Now().Add(2 * time.Hour),
			},
			repoErr: nil,
			wantErr: nil,
		},
		{
			name: "empty title",
			req: &domain.CreateEventRequest{
				Title:     "",
				StartTime: time.Now().Add(1 * time.Hour),
				EndTime:   time.Now().Add(2 * time.Hour),
			},
			wantErr: domain.ErrTitleRequired,
		},
		{
			name: "title too long",
			req: &domain.CreateEventRequest{
				Title:     string(make([]byte, 101)),
				StartTime: time.Now().Add(1 * time.Hour),
				EndTime:   time.Now().Add(2 * time.Hour),
			},
			wantErr: domain.ErrTitleTooLong,
		},
		{
			name: "invalid time range",
			req: &domain.CreateEventRequest{
				Title:     "Test",
				StartTime: time.Now().Add(2 * time.Hour),
				EndTime:   time.Now().Add(1 * time.Hour),
			},
			wantErr: domain.ErrInvalidTimeRange,
		},
		{
			name: "repository error",
			req: &domain.CreateEventRequest{
				Title:     "Test",
				StartTime: time.Now().Add(1 * time.Hour),
				EndTime:   time.Now().Add(2 * time.Hour),
			},
			repoErr: errors.New("db error"),
			wantErr: errors.New("db error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &mocks.MockEventsRepository{
				CreateFunc: func(ctx context.Context, event *domain.Event) error {
					return tt.repoErr
				},
			}
			uc := NewEventsUsecase(mockRepo)

			event, err := uc.Create(context.Background(), tt.req)

			if tt.wantErr != nil {
				if err == nil {
					t.Errorf("expected error %v, got nil", tt.wantErr)
				} else if !errors.Is(err, tt.wantErr) && err.Error() != tt.wantErr.Error() {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if event.ID == "" {
				t.Error("expected non-empty ID")
			}
			if event.Title != tt.req.Title {
				t.Errorf("expected title %s, got %s", tt.req.Title, event.Title)
			}
			if event.CreatedAt.IsZero() {
				t.Error("expected non-zero CreatedAt")
			}
		})
	}
}

func TestGetAllEvents(t *testing.T) {
	events := []*domain.Event{
		{ID: "1", Title: "Event 1"},
		{ID: "2", Title: "Event 2"},
	}

	mockRepo := &mocks.MockEventsRepository{
		GetAllFunc: func(ctx context.Context) ([]*domain.Event, error) {
			return events, nil
		},
	}
	uc := NewEventsUsecase(mockRepo)

	result, err := uc.GetAll(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result) != 2 {
		t.Errorf("expected 2 events, got %d", len(result))
	}
}

func TestGetEventByID(t *testing.T) {
	event := &domain.Event{ID: "test-uuid", Title: "Test Event"}

	mockRepo := &mocks.MockEventsRepository{
		GetByIDFunc: func(ctx context.Context, id string) (*domain.Event, error) {
			if id == "test-uuid" {
				return event, nil
			}
			return nil, errors.New("not found")
		},
	}
	uc := NewEventsUsecase(mockRepo)

	result, err := uc.GetByID(context.Background(), "test-uuid")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.ID != event.ID {
		t.Errorf("expected ID %s, got %s", event.ID, result.ID)
	}
}
