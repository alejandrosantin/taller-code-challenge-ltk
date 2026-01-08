package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"taller-code-challenge-ltk/business/domain"
	"taller-code-challenge-ltk/business/repository"
)

type EventsUsecase interface {
	Create(ctx context.Context, req *domain.CreateEventRequest) (*domain.Event, error)
	GetAll(ctx context.Context) ([]*domain.Event, error)
	GetByID(ctx context.Context, id string) (*domain.Event, error)
}

type eventsUsecase struct {
	repo repository.EventsRepository
}

func (u *eventsUsecase) Create(ctx context.Context, req *domain.CreateEventRequest) (*domain.Event, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	event := &domain.Event{
		ID:          uuid.New().String(),
		Title:       req.Title,
		Description: req.Description,
		StartTime:   req.StartTime,
		EndTime:     req.EndTime,
		CreatedAt:   time.Now().UTC(),
	}

	if err := u.repo.Create(ctx, event); err != nil {
		return nil, err
	}

	return event, nil
}

func (u *eventsUsecase) GetAll(ctx context.Context) ([]*domain.Event, error) {
	return u.repo.GetAll(ctx)
}

func (u *eventsUsecase) GetByID(ctx context.Context, id string) (*domain.Event, error) {
	return u.repo.GetByID(ctx, id)
}

func NewEventsUsecase(repo repository.EventsRepository) EventsUsecase {
	return &eventsUsecase{repo: repo}
}
