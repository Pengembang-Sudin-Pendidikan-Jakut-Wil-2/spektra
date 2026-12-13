package controllers

import (
	"spektra-backend/pkg"
	"spektra-backend/src/config"
	"spektra-backend/src/dtos"
	"spektra-backend/src/modules/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AuthController struct {
	authService services.AuthService
}

func NewAuthController(db *gorm.DB, cfg *config.Config) *AuthController {
	return &AuthController{
		authService: services.NewAuthService(db, cfg),
	}
}

func (ctrl *AuthController) Login(c *gin.Context) {
	var req dtos.LoginRequest

	// Bind JSON request
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.BadRequestResponse(c, "Invalid request body", err.Error())
		return
	}

	// Validate request
	if err := pkg.ValidateStruct(req); err != nil {
		pkg.ValidationErrorResponse(c, pkg.FormatValidationErrors(err))
		return
	}

	// Call service
	response, err := ctrl.authService.Login(&req)
	if err != nil {
		pkg.BadRequestResponse(c, err.Error(), nil)
		return
	}

	// Success response
	pkg.SuccessResponse(c, "Login berhasil", response)
}

func (ctrl *AuthController) Logout(c *gin.Context) {
	// Get user ID from context (set by auth middleware)
	userID, exists := c.Get("userID")
	if !exists {
		pkg.UnauthorizedResponse(c, "Unauthorized")
		return
	}

	// Call service
	err := ctrl.authService.Logout(userID.(uint))
	if err != nil {
		pkg.BadRequestResponse(c, err.Error(), nil)
		return
	}

	// Success response
	pkg.SuccessResponse(c, "Logout berhasil", nil)
}
