package services

import (
	"errors"
	"spektra-backend/pkg"
	"spektra-backend/src/dtos"
	"spektra-backend/src/modules/models"
	"spektra-backend/src/modules/repositories"

	"gorm.io/gorm"
)

type RoleService interface {
	Create(req dtos.CreateRoleRequest) (*dtos.RoleDetailResponse, error)
	GetAll(pagination *pkg.Pagination, name string) ([]dtos.RoleDetailResponse, *pkg.PaginationMeta, error)
	GetByID(id uint) (*dtos.RoleDetailResponse, error)
	Update(id uint, req dtos.UpdateRoleRequest) (*dtos.RoleDetailResponse, error)
	Delete(id uint) error
}

type roleService struct {
	db             *gorm.DB
	roleRepo       repositories.RoleRepository
	permissionRepo repositories.PermissionRepository
}

func NewRoleService(db *gorm.DB, roleRepo repositories.RoleRepository, permissionRepo repositories.PermissionRepository) RoleService {
	return &roleService{
		db:             db,
		roleRepo:       roleRepo,
		permissionRepo: permissionRepo,
	}
}

func (s *roleService) Create(req dtos.CreateRoleRequest) (*dtos.RoleDetailResponse, error) {
	// Check if name exists
	exists, err := s.roleRepo.CheckNameExists(req.Name, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("role name already exists")
	}

	// Validate permission IDs if provided
	if len(req.PermissionIDs) > 0 {
		for _, permID := range req.PermissionIDs {
			_, err := s.permissionRepo.FindByID(permID)
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return nil, errors.New("one or more permission IDs not found")
				}
				return nil, err
			}
		}
	}

	// Start transaction
	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Create role
	role := models.Role{
		Name:        req.Name,
		DisplayName: req.DisplayName,
		Description: req.Description,
	}

	if err := tx.Create(&role).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Assign permissions if provided
	if len(req.PermissionIDs) > 0 {
		if err := role.SyncPermissions(tx, req.PermissionIDs); err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	// Reload role with permissions
	createdRole, err := s.roleRepo.FindByID(role.ID)
	if err != nil {
		return nil, err
	}

	return s.mapToResponse(createdRole), nil
}

func (s *roleService) GetAll(pagination *pkg.Pagination, name string) ([]dtos.RoleDetailResponse, *pkg.PaginationMeta, error) {
	offset := (pagination.Page - 1) * pagination.Limit

	roles, total, err := s.roleRepo.FindAll(pagination.Limit, offset, name)
	if err != nil {
		return nil, nil, err
	}

	var responses []dtos.RoleDetailResponse
	for _, role := range roles {
		responses = append(responses, *s.mapToResponse(&role))
	}

	meta := pkg.CalculatePaginationMeta(pagination.Page, pagination.Limit, total)

	return responses, meta, nil
}

func (s *roleService) GetByID(id uint) (*dtos.RoleDetailResponse, error) {
	role, err := s.roleRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("role not found")
		}
		return nil, err
	}

	return s.mapToResponse(role), nil
}

func (s *roleService) Update(id uint, req dtos.UpdateRoleRequest) (*dtos.RoleDetailResponse, error) {
	// Find existing role
	role, err := s.roleRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("role not found")
		}
		return nil, err
	}

	// Check name if provided
	if req.Name != nil {
		exists, err := s.roleRepo.CheckNameExists(*req.Name, id)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, errors.New("role name already exists")
		}
	}

	// Validate permission IDs if provided
	if req.PermissionIDs != nil && len(*req.PermissionIDs) > 0 {
		for _, permID := range *req.PermissionIDs {
			_, err := s.permissionRepo.FindByID(permID)
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return nil, errors.New("one or more permission IDs not found")
				}
				return nil, err
			}
		}
	}

	// Start transaction
	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Update fields
	if req.Name != nil {
		role.Name = *req.Name
	}
	if req.DisplayName != nil {
		role.DisplayName = *req.DisplayName
	}
	if req.Description != nil {
		role.Description = *req.Description
	}

	if err := tx.Save(&role).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Update permissions if provided
	if req.PermissionIDs != nil {
		if err := role.SyncPermissions(tx, *req.PermissionIDs); err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	// Reload role with permissions
	updatedRole, err := s.roleRepo.FindByID(role.ID)
	if err != nil {
		return nil, err
	}

	return s.mapToResponse(updatedRole), nil
}

func (s *roleService) Delete(id uint) error {
	role, err := s.roleRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("role not found")
		}
		return err
	}

	return s.roleRepo.Delete(role)
}

func (s *roleService) mapToResponse(role *models.Role) *dtos.RoleDetailResponse {
	var permissions []dtos.PermissionResponse
	for _, perm := range role.Permissions {
		permissions = append(permissions, dtos.PermissionResponse{
			ID:          perm.ID,
			Name:        perm.Name,
			DisplayName: perm.DisplayName,
			Description: perm.Description,
			CreatedAt:   perm.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:   perm.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &dtos.RoleDetailResponse{
		ID:          role.ID,
		Name:        role.Name,
		DisplayName: role.DisplayName,
		Description: role.Description,
		Permissions: permissions,
		CreatedAt:   role.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   role.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}
