package mocks

import (
	"context"
	"taller-code-challenge-ltk/business/domain"
)

type MockEventsUsecase struct {
	CreateFunc  func(ctx context.Context, req *domain.CreateEventRequest) (*domain.Event, error)
	GetAllFunc  func(ctx context.Context) ([]*domain.Event, error)
	GetByIDFunc func(ctx context.Context, id string) (*domain.Event, error)
}

func (m *MockEventsUsecase) Create(ctx context.Context, req *domain.CreateEventRequest) (*domain.Event, error) {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, req)
	}
	return nil, nil
}

func (m *MockEventsUsecase) GetAll(ctx context.Context) ([]*domain.Event, error) {
	if m.GetAllFunc != nil {
		return m.GetAllFunc(ctx)
	}
	return nil, nil
}

func (m *MockEventsUsecase) GetByID(ctx context.Context, id string) (*domain.Event, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return nil, nil
}
