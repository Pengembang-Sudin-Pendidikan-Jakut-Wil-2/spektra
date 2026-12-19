package services

import (
	"errors"
	"spektra-backend/pkg"
	"spektra-backend/src/dtos"
	"spektra-backend/src/modules/models"
	"spektra-backend/src/modules/repositories"

	"gorm.io/gorm"
)

type PermissionService interface {
	Create(req dtos.CreatePermissionRequest) (*dtos.PermissionDetailResponse, error)
	GetAll(pagination *pkg.Pagination, name, groupName string) ([]dtos.PermissionDetailResponse, *pkg.PaginationMeta, error)
	GetByID(id uint) (*dtos.PermissionDetailResponse, error)
	Update(id uint, req dtos.UpdatePermissionRequest) (*dtos.PermissionDetailResponse, error)
	Delete(id uint) error
}

type permissionService struct {
	db   *gorm.DB
	repo repositories.PermissionRepository
}

func NewPermissionService(db *gorm.DB, repo repositories.PermissionRepository) PermissionService {
	return &permissionService{
		db:   db,
		repo: repo,
	}
}

func (s *permissionService) Create(req dtos.CreatePermissionRequest) (*dtos.PermissionDetailResponse, error) {
	// Check if name exists
	exists, err := s.repo.CheckNameExists(req.Name, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("permission name already exists")
	}

	// Create permission
	permission := models.Permission{
		Name:        req.Name,
		DisplayName: req.DisplayName,
		Description: req.Description,
		GroupName:   req.GroupName,
	}

	if err := s.repo.Create(&permission); err != nil {
		return nil, err
	}

	return s.mapToResponse(&permission), nil
}

func (s *permissionService) GetAll(pagination *pkg.Pagination, name, groupName string) ([]dtos.PermissionDetailResponse, *pkg.PaginationMeta, error) {
	offset := (pagination.Page - 1) * pagination.Limit

	permissions, total, err := s.repo.FindAll(pagination.Limit, offset, name, groupName)
	if err != nil {
		return nil, nil, err
	}

	var responses []dtos.PermissionDetailResponse
	for _, permission := range permissions {
		responses = append(responses, *s.mapToResponse(&permission))
	}

	meta := pkg.CalculatePaginationMeta(pagination.Page, pagination.Limit, total)

	return responses, meta, nil
}

func (s *permissionService) GetByID(id uint) (*dtos.PermissionDetailResponse, error) {
	permission, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("permission not found")
		}
		return nil, err
	}

	return s.mapToResponse(permission), nil
}

func (s *permissionService) Update(id uint, req dtos.UpdatePermissionRequest) (*dtos.PermissionDetailResponse, error) {
	// Find existing permission
	permission, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("permission not found")
		}
		return nil, err
	}

	// Check name if provided
	if req.Name != nil {
		exists, err := s.repo.CheckNameExists(*req.Name, id)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, errors.New("permission name already exists")
		}
		permission.Name = *req.Name
	}

	// Update fields
	if req.DisplayName != nil {
		permission.DisplayName = *req.DisplayName
	}
	if req.Description != nil {
		permission.Description = *req.Description
	}
	if req.GroupName != nil {
		permission.GroupName = *req.GroupName
	}

	if err := s.repo.Update(permission); err != nil {
		return nil, err
	}

	// Reload permission
	updatedPermission, err := s.repo.FindByID(permission.ID)
	if err != nil {
		return nil, err
	}

	return s.mapToResponse(updatedPermission), nil
}

func (s *permissionService) Delete(id uint) error {
	permission, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("permission not found")
		}
		return err
	}

	return s.repo.Delete(permission)
}

func (s *permissionService) mapToResponse(permission *models.Permission) *dtos.PermissionDetailResponse {
	return &dtos.PermissionDetailResponse{
		ID:          permission.ID,
		Name:        permission.Name,
		DisplayName: permission.DisplayName,
		Description: permission.Description,
		GroupName:   permission.GroupName,
		CreatedAt:   permission.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   permission.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}
