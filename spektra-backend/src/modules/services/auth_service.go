package services

import (
	"errors"
	"spektra-backend/pkg"
	"spektra-backend/src/config"
	"spektra-backend/src/dtos"
	"spektra-backend/src/modules/repositories"

	"gorm.io/gorm"
)

type AuthService interface {
	Login(req *dtos.LoginRequest) (*dtos.LoginResponse, error)
	Logout(userID uint) error
}

type authService struct {
	userRepo repositories.UserRepository
	db       *gorm.DB
	cfg      *config.Config
}

func NewAuthService(db *gorm.DB, cfg *config.Config) AuthService {
	return &authService{
		userRepo: repositories.NewUserRepository(db),
		db:       db,
		cfg:      cfg,
	}
}

func (s *authService) Login(req *dtos.LoginRequest) (*dtos.LoginResponse, error) {
	// Find user by username
	user, err := s.userRepo.FindByUsername(req.Username)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.New("username atau password salah")
		}
		return nil, err
	}

	// Check if user is active
	if !user.IsActive {
		return nil, errors.New("akun tidak aktif")
	}

	// Verify password
	if !pkg.CheckPassword(user.Password, req.Password) {
		return nil, errors.New("username atau password salah")
	}

	// Get user permissions
	permissions, err := user.GetPermissions(s.db)
	if err != nil {
		return nil, err
	}

	// Generate JWT token
	token, err := pkg.GenerateToken(user.ID, user.Username, "", s.cfg)
	if err != nil {
		return nil, errors.New("gagal generate token")
	}

	// Map roles
	roles := make([]dtos.RoleResponse, len(user.Roles))
	for i, role := range user.Roles {
		roles[i] = dtos.RoleResponse{
			ID:          role.ID,
			Name:        role.Name,
			DisplayName: role.DisplayName,
		}
	}

	// Map permissions
	perms := make([]dtos.PermissionResponse, len(permissions))
	for i, perm := range permissions {
		perms[i] = dtos.PermissionResponse{
			ID:          perm.ID,
			Name:        perm.Name,
			DisplayName: perm.DisplayName,
		}
	}

	// Build response
	response := &dtos.LoginResponse{
		Token: token,
		User: dtos.UserResponse{
			ID:          user.ID,
			Name:        user.Name,
			Username:    user.Username,
			IsActive:    user.IsActive,
			Roles:       roles,
			Permissions: perms,
		},
	}

	return response, nil
}

func (s *authService) Logout(userID uint) error {
	// For client-side logout, we just return success
	// The client will remove the token from storage (localStorage/cookies)
	// Token will naturally expire after JWT_EXPIRED time (24h)
	
	// Optional: You can add logging here
	// log.Printf("User ID %d logged out at %s", userID, time.Now())
	
	return nil
}
