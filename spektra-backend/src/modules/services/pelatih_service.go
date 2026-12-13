package services

import (
	"errors"
	"mime/multipart"
	"spektra-backend/pkg"
	"spektra-backend/src/config"
	"spektra-backend/src/dtos"
	"spektra-backend/src/modules/models"
	"spektra-backend/src/modules/repositories"
	"time"

	"gorm.io/gorm"
)

type PelatihService interface {
	Create(req *dtos.CreatePelatihRequest) (*dtos.PelatihResponse, error)
	CreateWithFiles(req *dtos.CreatePelatihRequest, ktpFile, fotoProfilFile, npwpFile, rekeningFile *multipart.FileHeader) (*dtos.PelatihResponse, error)
	GetByID(id uint) (*dtos.PelatihResponse, error)
	GetAll(pagination *pkg.Pagination, nama, email, nik, username string, roleID *uint, isActive *bool) ([]dtos.PelatihResponse, *pkg.PaginationMeta, error)
	Update(id uint, req *dtos.UpdatePelatihRequest) (*dtos.PelatihResponse, error)
	UpdateWithFiles(id uint, req *dtos.UpdatePelatihRequest, ktpFile, fotoProfilFile, npwpFile, rekeningFile *multipart.FileHeader) (*dtos.PelatihResponse, error)
	Delete(id uint) error
}

type pelatihService struct {
	repo    repositories.PelatihRepository
	storage *pkg.StorageService
	cfg     *config.Config
	db      *gorm.DB
}

func NewPelatihService(db *gorm.DB, cfg *config.Config) PelatihService {
	return &pelatihService{
		repo:    repositories.NewPelatihRepository(db),
		storage: pkg.NewStorageService(cfg),
		cfg:     cfg,
		db:      db,
	}
}

func (s *pelatihService) Create(req *dtos.CreatePelatihRequest) (*dtos.PelatihResponse, error) {
	// Check if username already exists
	existingPelatih, _ := s.repo.FindByUsername(req.Username)
	if existingPelatih != nil {
		return nil, errors.New("username sudah digunakan")
	}

	// Hash password
	hashedPassword, err := pkg.HashPassword(req.Password)
	if err != nil {
		return nil, errors.New("gagal hash password")
	}

	// Create pelatih
	pelatih := &models.Pelatih{
		Nama:          req.Nama,
		Username:      req.Username,
		Password:      hashedPassword,
		NIK:           req.NIK,
		Telepon:       req.Telepon,
		Email:         req.Email,
		NPWP:          req.NPWP,
		NomorRekening: req.NomorRekening,
		IsActive:      true,
	}

	if err := s.repo.Create(pelatih); err != nil {
		return nil, errors.New("gagal membuat pelatih")
	}

	return s.mapToResponse(pelatih), nil
}

func (s *pelatihService) CreateWithFiles(req *dtos.CreatePelatihRequest, ktpFile, fotoProfilFile, npwpFile, rekeningFile *multipart.FileHeader) (*dtos.PelatihResponse, error) {
	// Check if username already exists
	existingPelatih, _ := s.repo.FindByUsername(req.Username)
	if existingPelatih != nil {
		return nil, errors.New("username sudah digunakan")
	}

	// Hash password
	hashedPassword, err := pkg.HashPassword(req.Password)
	if err != nil {
		return nil, errors.New("gagal hash password")
	}

	// Start transaction
	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Create pelatih
	pelatih := &models.Pelatih{
		Nama:          req.Nama,
		Username:      req.Username,
		Password:      hashedPassword,
		NIK:           req.NIK,
		Telepon:       req.Telepon,
		Email:         req.Email,
		NPWP:          req.NPWP,
		NomorRekening: req.NomorRekening,
		IsActive:      true,
	}

	if err := tx.Create(pelatih).Error; err != nil {
		tx.Rollback()
		return nil, errors.New("gagal membuat pelatih")
	}

	// Assign role
	if err := pelatih.AssignRole(tx, req.RoleID); err != nil {
		tx.Rollback()
		return nil, errors.New("gagal assign role")
	}

	// Upload files if provided
	var uploadedFiles []string
	var uploadErr error

	if ktpFile != nil {
		fileURL, err := s.uploadFileToR2(ktpFile, "ktp")
		if err != nil {
			tx.Rollback()
			// Delete uploaded files
			for _, url := range uploadedFiles {
				s.storage.DeleteFile(url)
			}
			return nil, errors.New("gagal upload file KTP: " + err.Error())
		}
		uploadedFiles = append(uploadedFiles, fileURL)
		pelatih.KTPUrl = &fileURL
		if err := tx.Model(pelatih).Update("ktp_url", fileURL).Error; err != nil {
			uploadErr = err
		}
	}

	if uploadErr == nil && fotoProfilFile != nil {
		fileURL, err := s.uploadFileToR2(fotoProfilFile, "foto_profil")
		if err != nil {
			tx.Rollback()
			for _, url := range uploadedFiles {
				s.storage.DeleteFile(url)
			}
			return nil, errors.New("gagal upload foto profil: " + err.Error())
		}
		uploadedFiles = append(uploadedFiles, fileURL)
		pelatih.FotoProfilUrl = &fileURL
		if err := tx.Model(pelatih).Update("foto_profil_url", fileURL).Error; err != nil {
			uploadErr = err
		}
	}

	if uploadErr == nil && npwpFile != nil {
		fileURL, err := s.uploadFileToR2(npwpFile, "npwp")
		if err != nil {
			tx.Rollback()
			for _, url := range uploadedFiles {
				s.storage.DeleteFile(url)
			}
			return nil, errors.New("gagal upload file NPWP: " + err.Error())
		}
		uploadedFiles = append(uploadedFiles, fileURL)
		pelatih.NPWPUrl = &fileURL
		if err := tx.Model(pelatih).Update("npwp_url", fileURL).Error; err != nil {
			uploadErr = err
		}
	}

	if uploadErr == nil && rekeningFile != nil {
		fileURL, err := s.uploadFileToR2(rekeningFile, "rekening")
		if err != nil {
			tx.Rollback()
			for _, url := range uploadedFiles {
				s.storage.DeleteFile(url)
			}
			return nil, errors.New("gagal upload file rekening: " + err.Error())
		}
		uploadedFiles = append(uploadedFiles, fileURL)
		pelatih.RekeningUrl = &fileURL
		if err := tx.Model(pelatih).Update("rekening_url", fileURL).Error; err != nil {
			uploadErr = err
		}
	}

	// If any error occurred, rollback and delete uploaded files
	if uploadErr != nil {
		tx.Rollback()
		for _, url := range uploadedFiles {
			s.storage.DeleteFile(url)
		}
		return nil, errors.New("gagal update data pelatih")
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		// Delete uploaded files if commit fails
		for _, url := range uploadedFiles {
			s.storage.DeleteFile(url)
		}
		return nil, errors.New("gagal menyimpan data")
	}

	// Get updated pelatih
	updatedPelatih, _ := s.repo.FindByID(pelatih.ID)
	return s.mapToResponse(updatedPelatih), nil
}

func (s *pelatihService) GetByID(id uint) (*dtos.PelatihResponse, error) {
	pelatih, err := s.repo.FindByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.New("pelatih tidak ditemukan")
		}
		return nil, err
	}

	return s.mapToResponse(pelatih), nil
}

func (s *pelatihService) GetAll(pagination *pkg.Pagination, nama, email, nik, username string, roleID *uint, isActive *bool) ([]dtos.PelatihResponse, *pkg.PaginationMeta, error) {
	pelatih, total, err := s.repo.FindAll(pagination, nama, email, nik, username, roleID, isActive)
	if err != nil {
		return nil, nil, err
	}

	responses := make([]dtos.PelatihResponse, len(pelatih))
	for i, p := range pelatih {
		responses[i] = *s.mapToResponse(&p)
	}

	meta := pkg.CalculatePaginationMeta(pagination.Page, pagination.Limit, total)

	return responses, meta, nil
}

func (s *pelatihService) Update(id uint, req *dtos.UpdatePelatihRequest) (*dtos.PelatihResponse, error) {
	// Find existing pelatih
	pelatih, err := s.repo.FindByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.New("pelatih tidak ditemukan")
		}
		return nil, err
	}

	// Check username uniqueness if changed
	if req.Username != nil && *req.Username != pelatih.Username {
		existingPelatih, _ := s.repo.FindByUsername(*req.Username)
		if existingPelatih != nil && existingPelatih.ID != id {
			return nil, errors.New("username sudah digunakan")
		}
		pelatih.Username = *req.Username
	}

	// Update fields
	if req.Nama != nil {
		pelatih.Nama = *req.Nama
	}
	if req.Password != nil {
		hashedPassword, err := pkg.HashPassword(*req.Password)
		if err != nil {
			return nil, errors.New("gagal hash password")
		}
		pelatih.Password = hashedPassword
	}
	if req.NIK != nil {
		pelatih.NIK = req.NIK
	}
	if req.Telepon != nil {
		pelatih.Telepon = req.Telepon
	}
	if req.Email != nil {
		pelatih.Email = req.Email
	}
	if req.NPWP != nil {
		pelatih.NPWP = req.NPWP
	}
	if req.NomorRekening != nil {
		pelatih.NomorRekening = req.NomorRekening
	}
	if req.IsActive != nil {
		pelatih.IsActive = *req.IsActive
	}

	// Save changes
	if err := s.repo.Update(pelatih); err != nil {
		return nil, errors.New("gagal update pelatih")
	}

	return s.mapToResponse(pelatih), nil
}

func (s *pelatihService) UpdateWithFiles(id uint, req *dtos.UpdatePelatihRequest, ktpFile, fotoProfilFile, npwpFile, rekeningFile *multipart.FileHeader) (*dtos.PelatihResponse, error) {
	// Find existing pelatih
	pelatih, err := s.repo.FindByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.New("pelatih tidak ditemukan")
		}
		return nil, err
	}

	// Check username uniqueness if changed
	if req.Username != nil && *req.Username != pelatih.Username {
		existingPelatih, _ := s.repo.FindByUsername(*req.Username)
		if existingPelatih != nil && existingPelatih.ID != id {
			return nil, errors.New("username sudah digunakan")
		}
		pelatih.Username = *req.Username
	}

	// Update fields
	if req.Nama != nil {
		pelatih.Nama = *req.Nama
	}
	if req.Password != nil {
		hashedPassword, err := pkg.HashPassword(*req.Password)
		if err != nil {
			return nil, errors.New("gagal hash password")
		}
		pelatih.Password = hashedPassword
	}
	if req.NIK != nil {
		pelatih.NIK = req.NIK
	}
	if req.Telepon != nil {
		pelatih.Telepon = req.Telepon
	}
	if req.Email != nil {
		pelatih.Email = req.Email
	}
	if req.NPWP != nil {
		pelatih.NPWP = req.NPWP
	}
	if req.NomorRekening != nil {
		pelatih.NomorRekening = req.NomorRekening
	}
	if req.IsActive != nil {
		pelatih.IsActive = *req.IsActive
	}

	// Save basic data first
	if err := s.repo.Update(pelatih); err != nil {
		return nil, errors.New("gagal update pelatih")
	}

	// Update role if provided
	if req.RoleID != nil {
		// Remove old roles
		s.db.Exec("DELETE FROM pelatih_roles_spektra WHERE pelatih_id = ?", id)
		// Assign new role
		if err := pelatih.AssignRole(s.db, *req.RoleID); err != nil {
			return nil, errors.New("gagal update role")
		}
	}

	// Upload new files if provided
	if ktpFile != nil {
		oldURL := pelatih.KTPUrl
		if err := s.uploadSingleFile(id, "ktp", ktpFile, &pelatih.KTPUrl); err != nil {
			return nil, err
		}
		if oldURL != nil {
			s.storage.DeleteFile(*oldURL)
		}
	}
	if fotoProfilFile != nil {
		oldURL := pelatih.FotoProfilUrl
		if err := s.uploadSingleFile(id, "foto_profil", fotoProfilFile, &pelatih.FotoProfilUrl); err != nil {
			return nil, err
		}
		if oldURL != nil {
			s.storage.DeleteFile(*oldURL)
		}
	}
	if npwpFile != nil {
		oldURL := pelatih.NPWPUrl
		if err := s.uploadSingleFile(id, "npwp", npwpFile, &pelatih.NPWPUrl); err != nil {
			return nil, err
		}
		if oldURL != nil {
			s.storage.DeleteFile(*oldURL)
		}
	}
	if rekeningFile != nil {
		oldURL := pelatih.RekeningUrl
		if err := s.uploadSingleFile(id, "rekening", rekeningFile, &pelatih.RekeningUrl); err != nil {
			return nil, err
		}
		if oldURL != nil {
			s.storage.DeleteFile(*oldURL)
		}
	}

	// Get updated pelatih
	updatedPelatih, _ := s.repo.FindByID(id)
	return s.mapToResponse(updatedPelatih), nil
}

func (s *pelatihService) Delete(id uint) error {
	// Find pelatih to get file URLs
	pelatih, err := s.repo.FindByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.New("pelatih tidak ditemukan")
		}
		return err
	}

	// Delete files from R2
	if pelatih.KTPUrl != nil {
		s.storage.DeleteFile(*pelatih.KTPUrl)
	}
	if pelatih.FotoProfilUrl != nil {
		s.storage.DeleteFile(*pelatih.FotoProfilUrl)
	}
	if pelatih.NPWPUrl != nil {
		s.storage.DeleteFile(*pelatih.NPWPUrl)
	}
	if pelatih.RekeningUrl != nil {
		s.storage.DeleteFile(*pelatih.RekeningUrl)
	}

	// Soft delete pelatih
	if err := s.repo.Delete(id); err != nil {
		return errors.New("gagal menghapus pelatih")
	}

	return nil
}

// Helper function to upload single file
func (s *pelatihService) uploadSingleFile(pelatihID uint, fileType string, file *multipart.FileHeader, urlField **string) error {
	// Validate file type
	if !pkg.ValidateFileType(file.Filename, s.cfg.Upload.AllowedFileTypes) {
		return errors.New("tipe file tidak diizinkan")
	}

	// Validate file size
	if !pkg.ValidateFileSize(file.Size, s.cfg.Upload.MaxSize) {
		return errors.New("ukuran file terlalu besar")
	}

	// Upload to R2
	folder := "pelatih/" + fileType
	fileURL, err := s.storage.UploadFile(file, folder)
	if err != nil {
		return errors.New("gagal upload file")
	}

	// Update URL in database
	var fieldName string
	switch fileType {
	case "ktp":
		fieldName = "ktp_url"
	case "foto_profil":
		fieldName = "foto_profil_url"
	case "npwp":
		fieldName = "npwp_url"
	case "rekening":
		fieldName = "rekening_url"
	default:
		return errors.New("tipe file tidak valid")
	}

	if err := s.repo.UpdateFileURL(pelatihID, fieldName, &fileURL); err != nil {
		return errors.New("gagal update URL file")
	}

	*urlField = &fileURL
	return nil
}

// Helper function to upload file to R2 and return URL
func (s *pelatihService) uploadFileToR2(file *multipart.FileHeader, fileType string) (string, error) {
	// Validate file type
	if !pkg.ValidateFileType(file.Filename, s.cfg.Upload.AllowedFileTypes) {
		return "", errors.New("tipe file tidak diizinkan")
	}

	// Validate file size
	if !pkg.ValidateFileSize(file.Size, s.cfg.Upload.MaxSize) {
		return "", errors.New("ukuran file terlalu besar")
	}

	// Upload to R2
	folder := "pelatih/" + fileType
	fileURL, err := s.storage.UploadFile(file, folder)
	if err != nil {
		return "", err
	}

	return fileURL, nil
}

func (s *pelatihService) mapToResponse(pelatih *models.Pelatih) *dtos.PelatihResponse {
	// Map roles
	roles := make([]dtos.RoleResponse, len(pelatih.Roles))
	for i, role := range pelatih.Roles {
		roles[i] = dtos.RoleResponse{
			ID:          role.ID,
			Name:        role.Name,
			DisplayName: role.DisplayName,
		}
	}

	// Get permissions
	permissions, _ := pelatih.GetPermissions(s.db)
	perms := make([]dtos.PermissionResponse, len(permissions))
	for i, perm := range permissions {
		perms[i] = dtos.PermissionResponse{
			ID:          perm.ID,
			Name:        perm.Name,
			DisplayName: perm.DisplayName,
		}
	}

	return &dtos.PelatihResponse{
		ID:             pelatih.ID,
		Nama:           pelatih.Nama,
		Username:       pelatih.Username,
		NIK:            pelatih.NIK,
		Telepon:        pelatih.Telepon,
		Email:          pelatih.Email,
		NPWP:           pelatih.NPWP,
		NomorRekening:  pelatih.NomorRekening,
		KTPUrl:         pkg.BuildPublicURL(s.cfg, pelatih.KTPUrl),
		FotoProfilUrl:  pkg.BuildPublicURL(s.cfg, pelatih.FotoProfilUrl),
		NPWPUrl:        pkg.BuildPublicURL(s.cfg, pelatih.NPWPUrl),
		RekeningUrl:    pkg.BuildPublicURL(s.cfg, pelatih.RekeningUrl),
		IsActive:       pelatih.IsActive,
		Roles:          roles,
		Permissions:    perms,
		CreatedAt:      pelatih.CreatedAt.Format(time.RFC3339),
		UpdatedAt:      pelatih.UpdatedAt.Format(time.RFC3339),
	}
}
