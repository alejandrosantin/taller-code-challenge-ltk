package mocks

import (
	"context"
	"taller-code-challenge-ltk/business/domain"
)

type MockEventsRepository struct {
	CreateFunc  func(ctx context.Context, event *domain.Event) error
	GetAllFunc  func(ctx context.Context) ([]*domain.Event, error)
	GetByIDFunc func(ctx context.Context, id string) (*domain.Event, error)
}

func (m *MockEventsRepository) Create(ctx context.Context, event *domain.Event) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, event)
	}
	return nil
}

func (m *MockEventsRepository) GetAll(ctx context.Context) ([]*domain.Event, error) {
	if m.GetAllFunc != nil {
		return m.GetAllFunc(ctx)
	}
	return nil, nil
}

func (m *MockEventsRepository) GetByID(ctx context.Context, id string) (*domain.Event, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return nil, nil
}
