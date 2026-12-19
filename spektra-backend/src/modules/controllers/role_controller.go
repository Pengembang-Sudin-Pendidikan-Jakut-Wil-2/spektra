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

type RoleController struct {
	roleService services.RoleService
}

func NewRoleController(db *gorm.DB) *RoleController {
	roleRepo := repositories.NewRoleRepository(db)
	permissionRepo := repositories.NewPermissionRepository(db)
	roleService := services.NewRoleService(db, roleRepo, permissionRepo)

	return &RoleController{
		roleService: roleService,
	}
}

func (ctrl *RoleController) Create(c *gin.Context) {
	var req dtos.CreateRoleRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	if err := pkg.ValidateStruct(req); err != nil {
		pkg.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	role, err := ctrl.roleService.Create(req)
	if err != nil {
		if err.Error() == "role name already exists" {
			pkg.ErrorResponse(c, http.StatusConflict, "Role name already exists", err.Error())
			return
		}
		if err.Error() == "one or more permission IDs not found" {
			pkg.ErrorResponse(c, http.StatusNotFound, "One or more permission IDs not found", err.Error())
			return
		}
		pkg.ErrorResponse(c, http.StatusInternalServerError, "Failed to create role", err.Error())
		return
	}

	pkg.CreatedResponse(c, "Role created successfully", role)
}

func (ctrl *RoleController) GetAll(c *gin.Context) {
	var req struct {
		Search struct {
			Name string `json:"name"`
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

	responses, meta, err := ctrl.roleService.GetAll(pagination, req.Search.Name)
	if err != nil {
		pkg.ErrorResponse(c, http.StatusInternalServerError, "Failed to get roles", err.Error())
		return
	}

	pkg.PaginatedSuccessResponse(c, "Roles retrieved successfully", responses, *meta)
}

func (ctrl *RoleController) GetByID(c *gin.Context) {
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

	role, err := ctrl.roleService.GetByID(req.ID)
	if err != nil {
		if err.Error() == "role not found" {
			pkg.ErrorResponse(c, http.StatusNotFound, "Role not found", err.Error())
			return
		}
		pkg.ErrorResponse(c, http.StatusInternalServerError, "Failed to get role", err.Error())
		return
	}

	pkg.SuccessResponse(c, "Role retrieved successfully", role)
}

func (ctrl *RoleController) Update(c *gin.Context) {
	var req struct {
		ID uint `json:"id" validate:"required"`
		dtos.UpdateRoleRequest
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	if req.ID == 0 {
		pkg.ErrorResponse(c, http.StatusBadRequest, "Role ID is required", nil)
		return
	}

	if err := pkg.ValidateStruct(req.UpdateRoleRequest); err != nil {
		pkg.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	role, err := ctrl.roleService.Update(req.ID, req.UpdateRoleRequest)
	if err != nil {
		if err.Error() == "role not found" {
			pkg.ErrorResponse(c, http.StatusNotFound, "Role not found", err.Error())
			return
		}
		if err.Error() == "role name already exists" {
			pkg.ErrorResponse(c, http.StatusConflict, "Role name already exists", err.Error())
			return
		}
		if err.Error() == "one or more permission IDs not found" {
			pkg.ErrorResponse(c, http.StatusNotFound, "One or more permission IDs not found", err.Error())
			return
		}
		pkg.ErrorResponse(c, http.StatusInternalServerError, "Failed to update role", err.Error())
		return
	}

	pkg.SuccessResponse(c, "Role updated successfully", role)
}

func (ctrl *RoleController) Delete(c *gin.Context) {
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

	if err := ctrl.roleService.Delete(req.ID); err != nil {
		if err.Error() == "role not found" {
			pkg.ErrorResponse(c, http.StatusNotFound, "Role not found", err.Error())
			return
		}
		pkg.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete role", err.Error())
		return
	}

	pkg.SuccessResponse(c, "Role deleted successfully (ID: "+idStr+")", nil)
}
