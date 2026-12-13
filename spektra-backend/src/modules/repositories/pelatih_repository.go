package repositories

import (
	"spektra-backend/pkg"
	"spektra-backend/src/modules/models"

	"gorm.io/gorm"
)

type PelatihRepository interface {
	Create(pelatih *models.Pelatih) error
	FindByID(id uint) (*models.Pelatih, error)
	FindByUsername(username string) (*models.Pelatih, error)
	FindAll(pagination *pkg.Pagination, nama, email, nik, username string, roleID *uint, isActive *bool) ([]models.Pelatih, int64, error)
	Update(pelatih *models.Pelatih) error
	Delete(id uint) error
	UpdateFileURL(id uint, field string, url *string) error
}

type pelatihRepository struct {
	db *gorm.DB
}

func NewPelatihRepository(db *gorm.DB) PelatihRepository {
	return &pelatihRepository{db: db}
}

func (r *pelatihRepository) Create(pelatih *models.Pelatih) error {
	return r.db.Create(pelatih).Error
}

func (r *pelatihRepository) FindByID(id uint) (*models.Pelatih, error) {
	var pelatih models.Pelatih
	err := r.db.Where("id = ?", id).Preload("Roles").First(&pelatih).Error
	if err != nil {
		return nil, err
	}
	return &pelatih, nil
}

func (r *pelatihRepository) FindByUsername(username string) (*models.Pelatih, error) {
	var pelatih models.Pelatih
	err := r.db.Where("username = ?", username).Preload("Roles").First(&pelatih).Error
	if err != nil {
		return nil, err
	}
	return &pelatih, nil
}

func (r *pelatihRepository) FindAll(pagination *pkg.Pagination, nama, email, nik, username string, roleID *uint, isActive *bool) ([]models.Pelatih, int64, error) {
	var pelatih []models.Pelatih
	var total int64

	query := r.db.Model(&models.Pelatih{})

	// Filter by nama
	if nama != "" {
		query = query.Where("nama ILIKE ?", "%"+nama+"%")
	}

	// Filter by email
	if email != "" {
		query = query.Where("email ILIKE ?", "%"+email+"%")
	}

	// Filter by nik
	if nik != "" {
		query = query.Where("nik ILIKE ?", "%"+nik+"%")
	}

	// Filter by username
	if username != "" {
		query = query.Where("username ILIKE ?", "%"+username+"%")
	}

	// Filter by role_id
	if roleID != nil {
		query = query.Joins("JOIN pelatih_roles_spektra ON pelatih_roles_spektra.pelatih_id = pelatih_spektra.id").
			Where("pelatih_roles_spektra.role_id = ?", *roleID)
	}

	// Filter by is_active
	if isActive != nil {
		query = query.Where("is_active = ?", *isActive)
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated data with Roles preloaded
	offset := (pagination.Page - 1) * pagination.Limit
	err := query.Preload("Roles").Limit(pagination.Limit).Offset(offset).Order("created_at DESC").Find(&pelatih).Error
	if err != nil {
		return nil, 0, err
	}

	return pelatih, total, nil
}

func (r *pelatihRepository) Update(pelatih *models.Pelatih) error {
	return r.db.Save(pelatih).Error
}

func (r *pelatihRepository) Delete(id uint) error {
	return r.db.Delete(&models.Pelatih{}, id).Error
}

func (r *pelatihRepository) UpdateFileURL(id uint, field string, url *string) error {
	return r.db.Model(&models.Pelatih{}).Where("id = ?", id).Update(field, url).Error
}
