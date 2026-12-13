package controllers

import (
	"net/http"
	"spektra-backend/pkg"
	"spektra-backend/src/dtos"
	"spektra-backend/src/modules/repositories"
	"spektra-backend/src/modules/services"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UserController struct {
	userService services.UserService
}

func NewUserController(db *gorm.DB) *UserController {
	userRepo := repositories.NewUserRepository(db)
	userService := services.NewUserService(db, userRepo)
	
	return &UserController{
		userService: userService,
	}
}

func (ctrl *UserController) Create(c *gin.Context) {
	var req dtos.CreateUserRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	if err := pkg.ValidateStruct(req); err != nil {
		pkg.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	user, err := ctrl.userService.Create(req)
	if err != nil {
		if err.Error() == "username already exists" {
			pkg.ErrorResponse(c, http.StatusConflict, "Username already exists", err.Error())
			return
		}
		pkg.ErrorResponse(c, http.StatusInternalServerError, "Failed to create user", err.Error())
		return
	}

	pkg.CreatedResponse(c, "User created successfully", user)
}

func (ctrl *UserController) GetAll(c *gin.Context) {
	var req struct {
		Search struct {
			Name     string `json:"name"`
			RoleID   *uint  `json:"role_id"`
			IsActive *bool  `json:"is_active"`
		} `json:"search"`
		Pagination struct {
			Page  int `json:"page"`
			Limit int `json:"limit"`
		} `json:"pagination"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		req.Pagination.Page = 1
		req.Pagination.Limit = 10
	}

	if req.Pagination.Page < 1 {
		req.Pagination.Page = 1
	}
	if req.Pagination.Limit < 1 {
		req.Pagination.Limit = 10
	}

	pagination := &pkg.Pagination{
		Page:  req.Pagination.Page,
		Limit: req.Pagination.Limit,
	}

	responses, meta, err := ctrl.userService.GetAll(pagination, req.Search.Name, req.Search.RoleID, req.Search.IsActive)
	if err != nil {
		pkg.ErrorResponse(c, http.StatusInternalServerError, "Failed to get users", err.Error())
		return
	}

	pkg.PaginatedSuccessResponse(c, "Users retrieved successfully", responses, *meta)
}

func (ctrl *UserController) GetByID(c *gin.Context) {
	var req struct {
		ID uint `json:"id" validate:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	if err := pkg.ValidateStruct(req); err != nil {
		pkg.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	user, err := ctrl.userService.GetByID(req.ID)
	if err != nil {
		if err.Error() == "user not found" {
			pkg.ErrorResponse(c, http.StatusNotFound, "User not found", err.Error())
			return
		}
		pkg.ErrorResponse(c, http.StatusInternalServerError, "Failed to get user", err.Error())
		return
	}

	pkg.SuccessResponse(c, "User retrieved successfully", user)
}

func (ctrl *UserController) Update(c *gin.Context) {
	var req struct {
		ID uint `json:"id" validate:"required"`
		dtos.UpdateUserRequest
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	if req.ID == 0 {
		pkg.ErrorResponse(c, http.StatusBadRequest, "User ID is required", nil)
		return
	}

	if err := pkg.ValidateStruct(req.UpdateUserRequest); err != nil {
		pkg.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	user, err := ctrl.userService.Update(req.ID, req.UpdateUserRequest)
	if err != nil {
		if err.Error() == "user not found" {
			pkg.ErrorResponse(c, http.StatusNotFound, "User not found", err.Error())
			return
		}
		if err.Error() == "username already exists" {
			pkg.ErrorResponse(c, http.StatusConflict, "Username already exists", err.Error())
			return
		}
		pkg.ErrorResponse(c, http.StatusInternalServerError, "Failed to update user", err.Error())
		return
	}

	pkg.SuccessResponse(c, "User updated successfully", user)
}

func (ctrl *UserController) Delete(c *gin.Context) {
	var req struct {
		ID uint `json:"id" validate:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	if err := pkg.ValidateStruct(req); err != nil {
		pkg.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	idStr := strconv.FormatUint(uint64(req.ID), 10)

	if err := ctrl.userService.Delete(req.ID); err != nil {
		if err.Error() == "user not found" {
			pkg.ErrorResponse(c, http.StatusNotFound, "User not found", err.Error())
			return
		}
		pkg.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete user", err.Error())
		return
	}

	pkg.SuccessResponse(c, "User deleted successfully (ID: "+idStr+")", nil)
}
