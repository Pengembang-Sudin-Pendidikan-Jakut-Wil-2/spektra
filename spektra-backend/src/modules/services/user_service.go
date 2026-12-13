package services

import (
	"errors"
	"fmt"
	"spektra-backend/pkg"
	"spektra-backend/src/dtos"
	"spektra-backend/src/modules/models"
	"spektra-backend/src/modules/repositories"

	"gorm.io/gorm"
)

type UserService interface {
	Create(req dtos.CreateUserRequest) (*dtos.UserResponse, error)
	GetAll(pagination *pkg.Pagination, search string, roleID *uint, isActive *bool) ([]dtos.UserResponse, *pkg.PaginationMeta, error)
	GetByID(id uint) (*dtos.UserResponse, error)
	Update(id uint, req dtos.UpdateUserRequest) (*dtos.UserResponse, error)
	Delete(id uint) error
}

type userService struct {
	db       *gorm.DB
	userRepo repositories.UserRepository
}

func NewUserService(db *gorm.DB, userRepo repositories.UserRepository) UserService {
	return &userService{
		db:       db,
		userRepo: userRepo,
	}
}

func (s *userService) Create(req dtos.CreateUserRequest) (*dtos.UserResponse, error) {
	// Check if username exists
	exists, err := s.userRepo.CheckUsernameExists(req.Username, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("username already exists")
	}

	// Hash password
	hashedPassword, err := pkg.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// Set default IsActive if not provided
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	// Start transaction
	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Create user
	user := models.User{
		Name:     req.Name,
		Username: req.Username,
		Password: hashedPassword,
		IsActive: isActive,
	}

	if err := tx.Create(&user).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Assign role
	if err := user.AssignRole(tx, req.RoleID); err != nil {
		tx.Rollback()
		return nil, err
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	// Reload user with relations
	createdUser, err := s.userRepo.FindByID(user.ID)
	if err != nil {
		return nil, err
	}

	return s.mapToResponse(createdUser)
}

func (s *userService) GetAll(pagination *pkg.Pagination, search string, roleID *uint, isActive *bool) ([]dtos.UserResponse, *pkg.PaginationMeta, error) {
	offset := (pagination.Page - 1) * pagination.Limit

	users, total, err := s.userRepo.FindAll(pagination.Limit, offset, search, roleID, isActive)
	if err != nil {
		return nil, nil, err
	}

	var userResponses []dtos.UserResponse
	for _, user := range users {
		response, err := s.mapToResponse(&user)
		if err != nil {
			return nil, nil, err
		}
		userResponses = append(userResponses, *response)
	}

	meta := pkg.CalculatePaginationMeta(pagination.Page, pagination.Limit, total)

	return userResponses, meta, nil
}

func (s *userService) GetByID(id uint) (*dtos.UserResponse, error) {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return s.mapToResponse(user)
}

func (s *userService) Update(id uint, req dtos.UpdateUserRequest) (*dtos.UserResponse, error) {
	// Find existing user
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	// Check username if provided
	if req.Username != nil {
		exists, err := s.userRepo.CheckUsernameExists(*req.Username, id)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, errors.New("username already exists")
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
		user.Name = *req.Name
	}
	if req.Username != nil {
		user.Username = *req.Username
	}
	if req.Password != nil {
		hashedPassword, err := pkg.HashPassword(*req.Password)
		if err != nil {
			tx.Rollback()
			return nil, err
		}
		user.Password = hashedPassword
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}

	if err := tx.Save(&user).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Update role if provided
	if req.RoleID != nil {
		// Remove old roles
		if err := tx.Exec("DELETE FROM user_roles_spektra WHERE user_id = ?", user.ID).Error; err != nil {
			tx.Rollback()
			return nil, err
		}

		// Assign new role
		if err := user.AssignRole(tx, *req.RoleID); err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	// Reload user with relations
	updatedUser, err := s.userRepo.FindByID(user.ID)
	if err != nil {
		return nil, err
	}

	return s.mapToResponse(updatedUser)
}

func (s *userService) Delete(id uint) error {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("user not found")
		}
		return err
	}

	return s.userRepo.Delete(user)
}

func (s *userService) mapToResponse(user *models.User) (*dtos.UserResponse, error) {
	// Get permissions
	permissions, err := user.GetPermissions(s.db)
	if err != nil {
		return nil, fmt.Errorf("failed to get permissions: %w", err)
	}

	// Map roles
	var roles []dtos.RoleResponse
	for _, role := range user.Roles {
		roles = append(roles, dtos.RoleResponse{
			ID:          role.ID,
			Name:        role.Name,
			DisplayName: role.DisplayName,
			Description: role.Description,
			CreatedAt:   role.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:   role.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	// Map permissions
	var perms []dtos.PermissionResponse
	for _, perm := range permissions {
		perms = append(perms, dtos.PermissionResponse{
			ID:          perm.ID,
			Name:        perm.Name,
			DisplayName: perm.DisplayName,
			Description: perm.Description,
			CreatedAt:   perm.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:   perm.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &dtos.UserResponse{
		ID:          user.ID,
		Name:        user.Name,
		Username:    user.Username,
		IsActive:    user.IsActive,
		Roles:       roles,
		Permissions: perms,
		CreatedAt:   user.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   user.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}
