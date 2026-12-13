package controllers

import (
	"spektra-backend/pkg"
	"spektra-backend/src/config"
	"spektra-backend/src/dtos"
	"spektra-backend/src/modules/services"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PelatihController struct {
	service services.PelatihService
}

func NewPelatihController(db *gorm.DB, cfg *config.Config) *PelatihController {
	return &PelatihController{
		service: services.NewPelatihService(db, cfg),
	}
}

func (ctrl *PelatihController) Create(c *gin.Context) {
	// Parse multipart form
	if err := c.Request.ParseMultipartForm(10 << 20); err != nil { // 10 MB max
		pkg.BadRequestResponse(c, "Invalid multipart form", err.Error())
		return
	}

	// Parse role_id
	roleIDStr := c.PostForm("role_id")
	if roleIDStr == "" {
		pkg.BadRequestResponse(c, "role_id is required", nil)
		return
	}
	roleID, err := strconv.ParseUint(roleIDStr, 10, 32)
	if err != nil {
		pkg.BadRequestResponse(c, "Invalid role_id", nil)
		return
	}

	// Build request from form data
	req := dtos.CreatePelatihRequest{
		Nama:          c.PostForm("nama"),
		Username:      c.PostForm("username"),
		Password:      c.PostForm("password"),
		RoleID:        uint(roleID),
		NIK:           getStringPointer(c.PostForm("nik")),
		Telepon:       getStringPointer(c.PostForm("telepon")),
		Email:         getStringPointer(c.PostForm("email")),
		NPWP:          getStringPointer(c.PostForm("npwp")),
		NomorRekening: getStringPointer(c.PostForm("nomor_rekening")),
	}

	// Validate request
	if err := pkg.ValidateStruct(req); err != nil {
		pkg.ValidationErrorResponse(c, pkg.FormatValidationErrors(err))
		return
	}

	// Get uploaded files
	ktpFile, _ := c.FormFile("ktp_file")
	fotoProfilFile, _ := c.FormFile("foto_profil_file")
	npwpFile, _ := c.FormFile("npwp_file")
	rekeningFile, _ := c.FormFile("rekening_file")

	response, err := ctrl.service.CreateWithFiles(&req, ktpFile, fotoProfilFile, npwpFile, rekeningFile)
	if err != nil {
		pkg.BadRequestResponse(c, err.Error(), nil)
		return
	}

	pkg.CreatedResponse(c, "Pelatih berhasil dibuat", response)
}

func getStringPointer(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func (ctrl *PelatihController) GetByID(c *gin.Context) {
	var req struct {
		ID uint `json:"id" validate:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.BadRequestResponse(c, "Invalid request body", err.Error())
		return
	}

	if err := pkg.ValidateStruct(req); err != nil {
		pkg.ValidationErrorResponse(c, pkg.FormatValidationErrors(err))
		return
	}

	response, err := ctrl.service.GetByID(req.ID)
	if err != nil {
		pkg.NotFoundResponse(c, err.Error())
		return
	}

	pkg.SuccessResponse(c, "Data pelatih berhasil diambil", response)
}

func (ctrl *PelatihController) GetAll(c *gin.Context) {
	var req struct {
		Search struct {
			Nama     string `json:"nama"`
			Email    string `json:"email"`
			NIK      string `json:"nik"`
			Username string `json:"username"`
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

	responses, meta, err := ctrl.service.GetAll(pagination, req.Search.Nama, req.Search.Email, req.Search.NIK, req.Search.Username, req.Search.RoleID, req.Search.IsActive)
	if err != nil {
		pkg.BadRequestResponse(c, err.Error(), nil)
		return
	}

	pkg.PaginatedSuccessResponse(c, "Data pelatih berhasil diambil", responses, *meta)
}

func (ctrl *PelatihController) Update(c *gin.Context) {
	// Parse multipart form
	if err := c.Request.ParseMultipartForm(10 << 20); err != nil { // 10 MB max
		pkg.BadRequestResponse(c, "Invalid multipart form", err.Error())
		return
	}

	// Get ID
	idStr := c.PostForm("id")
	if idStr == "" {
		pkg.BadRequestResponse(c, "ID is required", nil)
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		pkg.BadRequestResponse(c, "Invalid ID", nil)
		return
	}

	// Parse role_id if provided
	var roleID *uint
	if roleIDStr := c.PostForm("role_id"); roleIDStr != "" {
		rid, err := strconv.ParseUint(roleIDStr, 10, 32)
		if err != nil {
			pkg.BadRequestResponse(c, "Invalid role_id", nil)
			return
		}
		ridUint := uint(rid)
		roleID = &ridUint
	}

	// Build update request
	updateReq := &dtos.UpdatePelatihRequest{
		Nama:          getStringPointer(c.PostForm("nama")),
		Username:      getStringPointer(c.PostForm("username")),
		Password:      getStringPointer(c.PostForm("password")),
		RoleID:        roleID,
		NIK:           getStringPointer(c.PostForm("nik")),
		Telepon:       getStringPointer(c.PostForm("telepon")),
		Email:         getStringPointer(c.PostForm("email")),
		NPWP:          getStringPointer(c.PostForm("npwp")),
		NomorRekening: getStringPointer(c.PostForm("nomor_rekening")),
	}

	// Handle is_active
	if isActiveStr := c.PostForm("is_active"); isActiveStr != "" {
		isActive := isActiveStr == "true" || isActiveStr == "1"
		updateReq.IsActive = &isActive
	}

	// Validate
	if err := pkg.ValidateStruct(updateReq); err != nil {
		pkg.ValidationErrorResponse(c, pkg.FormatValidationErrors(err))
		return
	}

	// Get uploaded files
	ktpFile, _ := c.FormFile("ktp_file")
	fotoProfilFile, _ := c.FormFile("foto_profil_file")
	npwpFile, _ := c.FormFile("npwp_file")
	rekeningFile, _ := c.FormFile("rekening_file")

	response, err := ctrl.service.UpdateWithFiles(uint(id), updateReq, ktpFile, fotoProfilFile, npwpFile, rekeningFile)
	if err != nil {
		pkg.BadRequestResponse(c, err.Error(), nil)
		return
	}

	pkg.SuccessResponse(c, "Pelatih berhasil diupdate", response)
}

func (ctrl *PelatihController) Delete(c *gin.Context) {
	var req struct {
		ID uint `json:"id" validate:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.BadRequestResponse(c, "Invalid request body", err.Error())
		return
	}

	if err := pkg.ValidateStruct(req); err != nil {
		pkg.ValidationErrorResponse(c, pkg.FormatValidationErrors(err))
		return
	}

	if err := ctrl.service.Delete(req.ID); err != nil {
		pkg.BadRequestResponse(c, err.Error(), nil)
		return
	}

	pkg.SuccessResponse(c, "Pelatih berhasil dihapus", nil)
}
