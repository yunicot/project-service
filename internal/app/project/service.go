package project

import (
	"context"

	"github.com/google/uuid"
	"github.com/yunicot/project-service/internal/domain/entity"
)

type Service interface {
	List(ctx context.Context, params entity.ListParams) (entity.ListResult[entity.Project], error)
	Create(ctx context.Context, in CreateInput) (entity.Project, error)
	Update(ctx context.Context, in UpdateInput) (entity.Project, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type ServiceImpl struct {
}

func NewService() Service {
	return &ServiceImpl{}
}

func (s *ServiceImpl) List(ctx context.Context, params entity.ListParams) (entity.ListResult[entity.Project], error) {
	return entity.ListResult[entity.Project]{}, nil
}

func (s *ServiceImpl) Create(ctx context.Context, in CreateInput) (entity.Project, error) {
	return entity.Project{}, nil
}

func (s *ServiceImpl) Update(ctx context.Context, in UpdateInput) (entity.Project, error) {
	return entity.Project{}, nil
}

func (s *ServiceImpl) Delete(ctx context.Context, id uuid.UUID) error {
	return nil
}
