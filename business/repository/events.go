package repository

import (
	"context"
	"taller-code-challenge-ltk/business/domain"
)

type EventsRepository interface {
	Create(ctx context.Context, event *domain.Event) error
	GetAll(ctx context.Context) ([]*domain.Event, error)
	GetByID(ctx context.Context, id string) (*domain.Event, error)
}
