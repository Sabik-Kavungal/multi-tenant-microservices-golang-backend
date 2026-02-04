package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/saas-platform/microservices/catalog-service/internal/dto"
	"github.com/saas-platform/microservices/catalog-service/internal/model"
	"github.com/saas-platform/microservices/catalog-service/internal/repository"
)

type CatalogService interface {
	// Categories
	CreateCategory(ctx context.Context, tenantID uuid.UUID, req *dto.CreateCategoryRequest) (*dto.CategoryResponse, error)
	ListCategories(ctx context.Context, tenantID uuid.UUID, isActive *bool) ([]dto.CategoryResponse, error)
	UpdateCategory(ctx context.Context, tenantID, categoryID uuid.UUID, req *dto.UpdateCategoryRequest) (*dto.CategoryResponse, error)
	DeleteCategory(ctx context.Context, tenantID, categoryID uuid.UUID) error

	// Services
	CreateService(ctx context.Context, tenantID uuid.UUID, req *dto.CreateServiceRequest) (*dto.ServiceResponse, error)
	GetService(ctx context.Context, tenantID, serviceID uuid.UUID) (*dto.ServiceResponse, error)
	ListServices(ctx context.Context, tenantID uuid.UUID, categoryID *uuid.UUID, isActive *bool) ([]dto.ServiceResponse, error)
	UpdateService(ctx context.Context, tenantID, serviceID uuid.UUID, req *dto.UpdateServiceRequest) (*dto.ServiceResponse, error)
	DeleteService(ctx context.Context, tenantID, serviceID uuid.UUID) error
}

type catalogService struct {
	categoryRepo repository.CategoryRepository
	serviceRepo  repository.ServiceRepository
	logger       *zap.Logger
}

func NewCatalogService(
	categoryRepo repository.CategoryRepository,
	serviceRepo repository.ServiceRepository,
	logger *zap.Logger,
) CatalogService {
	return &catalogService{categoryRepo: categoryRepo, serviceRepo: serviceRepo, logger: logger}
}

// --- Categories ---

func (s *catalogService) CreateCategory(ctx context.Context, tenantID uuid.UUID, req *dto.CreateCategoryRequest) (*dto.CategoryResponse, error) {
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	c := &model.Category{
		ID:       uuid.New(),
		TenantID: tenantID,
		Name:     req.Name,
		IsActive: isActive,
	}
	if err := s.categoryRepo.Create(ctx, c); err != nil {
		s.logger.Error("Create category failed", zap.Error(err), zap.String("tenant_id", tenantID.String()))
		return nil, fmt.Errorf("failed to create category")
	}
	resp := dto.CategoryToResponse(c)
	return &resp, nil
}

func (s *catalogService) ListCategories(ctx context.Context, tenantID uuid.UUID, isActive *bool) ([]dto.CategoryResponse, error) {
	list, err := s.categoryRepo.ListByTenant(ctx, tenantID, isActive)
	if err != nil {
		s.logger.Error("List categories failed", zap.Error(err), zap.String("tenant_id", tenantID.String()))
		return nil, fmt.Errorf("failed to list categories")
	}
	out := make([]dto.CategoryResponse, len(list))
	for i := range list {
		out[i] = dto.CategoryToResponse(list[i])
	}
	return out, nil
}

func (s *catalogService) UpdateCategory(ctx context.Context, tenantID, categoryID uuid.UUID, req *dto.UpdateCategoryRequest) (*dto.CategoryResponse, error) {
	c, err := s.categoryRepo.FindByIDAndTenant(ctx, categoryID, tenantID)
	if err != nil {
		if errors.Is(err, repository.ErrCategoryNotFound) {
			return nil, fmt.Errorf("category not found")
		}
		return nil, fmt.Errorf("failed to get category")
	}
	if req.Name != nil {
		c.Name = *req.Name
	}
	if req.IsActive != nil {
		c.IsActive = *req.IsActive
	}
	if err := s.categoryRepo.Update(ctx, c); err != nil {
		if errors.Is(err, repository.ErrCategoryNotFound) {
			return nil, fmt.Errorf("category not found")
		}
		return nil, fmt.Errorf("failed to update category")
	}
	resp := dto.CategoryToResponse(c)
	return &resp, nil
}

func (s *catalogService) DeleteCategory(ctx context.Context, tenantID, categoryID uuid.UUID) error {
	n, err := s.categoryRepo.CountServicesByCategory(ctx, categoryID)
	if err != nil {
		return fmt.Errorf("failed to check category usage")
	}
	if n > 0 {
		return fmt.Errorf("cannot delete category with existing services")
	}
	if err := s.categoryRepo.SoftDelete(ctx, categoryID, tenantID); err != nil {
		if errors.Is(err, repository.ErrCategoryNotFound) {
			return fmt.Errorf("category not found")
		}
		return fmt.Errorf("failed to delete category")
	}
	return nil
}

// --- Services ---

func (s *catalogService) validateServiceForCreate(req *dto.CreateServiceRequest) error {
	if req.Name == "" {
		return fmt.Errorf("name is required")
	}
	if req.Price < 0 {
		return fmt.Errorf("price must be greater than or equal to 0")
	}
	switch req.BookingType {
	case model.BookingTypeTime:
		if req.DurationMinutes == nil || *req.DurationMinutes <= 0 {
			return fmt.Errorf("duration must be greater than 0 for TIME booking")
		}
	case model.BookingTypeToken, model.BookingTypeSeat:
		if req.Capacity == nil || *req.Capacity <= 0 {
			return fmt.Errorf("capacity is required for TOKEN and SEAT booking")
		}
	}
	return nil
}

func (s *catalogService) validateServiceUpdate(existing *model.Service, req *dto.UpdateServiceRequest) error {
	bt := existing.BookingType
	if req.BookingType != nil {
		bt = *req.BookingType
	}
	dur := existing.DurationMinutes
	if req.DurationMinutes != nil {
		dur = req.DurationMinutes
	}
	cap := existing.Capacity
	if req.Capacity != nil {
		cap = req.Capacity
	}

	switch bt {
	case model.BookingTypeTime:
		if dur == nil || *dur <= 0 {
			return fmt.Errorf("duration must be greater than 0 for TIME booking")
		}
	case model.BookingTypeToken, model.BookingTypeSeat:
		if cap == nil || *cap <= 0 {
			return fmt.Errorf("capacity is required for TOKEN and SEAT booking")
		}
	}
	if req.Price != nil && *req.Price < 0 {
		return fmt.Errorf("price must be greater than or equal to 0")
	}
	return nil
}

func (s *catalogService) CreateService(ctx context.Context, tenantID uuid.UUID, req *dto.CreateServiceRequest) (*dto.ServiceResponse, error) {
	if err := s.validateServiceForCreate(req); err != nil {
		return nil, err
	}

	categoryID, _ := uuid.Parse(req.CategoryID)
	cat, err := s.categoryRepo.FindByIDAndTenant(ctx, categoryID, tenantID)
	if err != nil || cat == nil {
		return nil, fmt.Errorf("category not found")
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	svc := &model.Service{
		ID:              uuid.New(),
		TenantID:        tenantID,
		CategoryID:      categoryID,
		Name:            req.Name,
		Description:     req.Description,
		BookingType:     req.BookingType,
		DurationMinutes: req.DurationMinutes,
		Capacity:        req.Capacity,
		Price:           req.Price,
		IsActive:        isActive,
	}
	if err := s.serviceRepo.Create(ctx, svc); err != nil {
		s.logger.Error("Create service failed", zap.Error(err), zap.String("tenant_id", tenantID.String()))
		return nil, fmt.Errorf("failed to create service")
	}
	resp := dto.ServiceToResponse(svc)
	return &resp, nil
}

func (s *catalogService) GetService(ctx context.Context, tenantID, serviceID uuid.UUID) (*dto.ServiceResponse, error) {
	svc, err := s.serviceRepo.FindByIDAndTenant(ctx, serviceID, tenantID)
	if err != nil {
		if errors.Is(err, repository.ErrServiceNotFound) {
			return nil, fmt.Errorf("service not found")
		}
		return nil, fmt.Errorf("failed to get service")
	}
	resp := dto.ServiceToResponse(svc)
	return &resp, nil
}

func (s *catalogService) ListServices(ctx context.Context, tenantID uuid.UUID, categoryID *uuid.UUID, isActive *bool) ([]dto.ServiceResponse, error) {
	list, err := s.serviceRepo.ListByTenant(ctx, tenantID, categoryID, isActive)
	if err != nil {
		s.logger.Error("List services failed", zap.Error(err), zap.String("tenant_id", tenantID.String()))
		return nil, fmt.Errorf("failed to list services")
	}
	out := make([]dto.ServiceResponse, len(list))
	for i := range list {
		out[i] = dto.ServiceToResponse(list[i])
	}
	return out, nil
}

func (s *catalogService) UpdateService(ctx context.Context, tenantID, serviceID uuid.UUID, req *dto.UpdateServiceRequest) (*dto.ServiceResponse, error) {
	svc, err := s.serviceRepo.FindByIDAndTenant(ctx, serviceID, tenantID)
	if err != nil {
		if errors.Is(err, repository.ErrServiceNotFound) {
			return nil, fmt.Errorf("service not found")
		}
		return nil, fmt.Errorf("failed to get service")
	}
	if err := s.validateServiceUpdate(svc, req); err != nil {
		return nil, err
	}

	if req.CategoryID != nil {
		cid, _ := uuid.Parse(*req.CategoryID)
		cat, err := s.categoryRepo.FindByIDAndTenant(ctx, cid, tenantID)
		if err != nil || cat == nil {
			return nil, fmt.Errorf("category not found")
		}
		svc.CategoryID = cid
	}
	if req.Name != nil {
		svc.Name = *req.Name
	}
	if req.Description != nil {
		svc.Description = req.Description
	}
	if req.BookingType != nil {
		svc.BookingType = *req.BookingType
	}
	if req.DurationMinutes != nil {
		svc.DurationMinutes = req.DurationMinutes
	}
	if req.Capacity != nil {
		svc.Capacity = req.Capacity
	}
	if req.Price != nil {
		svc.Price = *req.Price
	}
	if req.IsActive != nil {
		svc.IsActive = *req.IsActive
	}

	if err := s.serviceRepo.Update(ctx, svc); err != nil {
		if errors.Is(err, repository.ErrServiceNotFound) {
			return nil, fmt.Errorf("service not found")
		}
		return nil, fmt.Errorf("failed to update service")
	}
	resp := dto.ServiceToResponse(svc)
	return &resp, nil
}

func (s *catalogService) DeleteService(ctx context.Context, tenantID, serviceID uuid.UUID) error {
	if err := s.serviceRepo.SoftDelete(ctx, serviceID, tenantID); err != nil {
		if errors.Is(err, repository.ErrServiceNotFound) {
			return fmt.Errorf("service not found")
		}
		return fmt.Errorf("failed to delete service")
	}
	return nil
}
