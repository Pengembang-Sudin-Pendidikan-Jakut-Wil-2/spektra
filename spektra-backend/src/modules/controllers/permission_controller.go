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

type PermissionController struct {
	permissionService services.PermissionService
}

func NewPermissionController(db *gorm.DB) *PermissionController {
	permissionRepo := repositories.NewPermissionRepository(db)
	permissionService := services.NewPermissionService(db, permissionRepo)

	return &PermissionController{
		permissionService: permissionService,
	}
}

func (ctrl *PermissionController) Create(c *gin.Context) {
	var req dtos.CreatePermissionRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	if err := pkg.ValidateStruct(req); err != nil {
		pkg.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	permission, err := ctrl.permissionService.Create(req)
	if err != nil {
		if err.Error() == "permission name already exists" {
			pkg.ErrorResponse(c, http.StatusConflict, "Permission name already exists", err.Error())
			return
		}
		pkg.ErrorResponse(c, http.StatusInternalServerError, "Failed to create permission", err.Error())
		return
	}

	pkg.CreatedResponse(c, "Permission created successfully", permission)
}

func (ctrl *PermissionController) GetAll(c *gin.Context) {
	var req struct {
		Search struct {
			Name      string `json:"name"`
			GroupName string `json:"group_name"`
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

	responses, meta, err := ctrl.permissionService.GetAll(pagination, req.Search.Name, req.Search.GroupName)
	if err != nil {
		pkg.ErrorResponse(c, http.StatusInternalServerError, "Failed to get permissions", err.Error())
		return
	}

	pkg.PaginatedSuccessResponse(c, "Permissions retrieved successfully", responses, *meta)
}

func (ctrl *PermissionController) GetByID(c *gin.Context) {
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

	permission, err := ctrl.permissionService.GetByID(req.ID)
	if err != nil {
		if err.Error() == "permission not found" {
			pkg.ErrorResponse(c, http.StatusNotFound, "Permission not found", err.Error())
			return
		}
		pkg.ErrorResponse(c, http.StatusInternalServerError, "Failed to get permission", err.Error())
		return
	}

	pkg.SuccessResponse(c, "Permission retrieved successfully", permission)
}

func (ctrl *PermissionController) Update(c *gin.Context) {
	var req struct {
		ID uint `json:"id" validate:"required"`
		dtos.UpdatePermissionRequest
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	if req.ID == 0 {
		pkg.ErrorResponse(c, http.StatusBadRequest, "Permission ID is required", nil)
		return
	}

	if err := pkg.ValidateStruct(req.UpdatePermissionRequest); err != nil {
		pkg.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	permission, err := ctrl.permissionService.Update(req.ID, req.UpdatePermissionRequest)
	if err != nil {
		if err.Error() == "permission not found" {
			pkg.ErrorResponse(c, http.StatusNotFound, "Permission not found", err.Error())
			return
		}
		if err.Error() == "permission name already exists" {
			pkg.ErrorResponse(c, http.StatusConflict, "Permission name already exists", err.Error())
			return
		}
		pkg.ErrorResponse(c, http.StatusInternalServerError, "Failed to update permission", err.Error())
		return
	}

	pkg.SuccessResponse(c, "Permission updated successfully", permission)
}

func (ctrl *PermissionController) Delete(c *gin.Context) {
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

	if err := ctrl.permissionService.Delete(req.ID); err != nil {
		if err.Error() == "permission not found" {
			pkg.ErrorResponse(c, http.StatusNotFound, "Permission not found", err.Error())
			return
		}
		pkg.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete permission", err.Error())
		return
	}

	pkg.SuccessResponse(c, "Permission deleted successfully (ID: "+idStr+")", nil)
}
