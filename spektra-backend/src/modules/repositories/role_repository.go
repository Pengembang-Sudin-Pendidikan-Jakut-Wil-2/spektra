package repositories

import (
	"spektra-backend/src/modules/models"

	"gorm.io/gorm"
)

type RoleRepository interface {
	Create(role *models.Role) error
	FindAll(limit, offset int, name string) ([]models.Role, int64, error)
	FindByID(id uint) (*models.Role, error)
	FindByName(name string) (*models.Role, error)
	Update(role *models.Role) error
	Delete(role *models.Role) error
	CheckNameExists(name string, excludeID uint) (bool, error)
}

type roleRepository struct {
	db *gorm.DB
}

func NewRoleRepository(db *gorm.DB) RoleRepository {
	return &roleRepository{db: db}
}

func (r *roleRepository) Create(role *models.Role) error {
	return r.db.Create(role).Error
}

func (r *roleRepository) FindAll(limit, offset int, name string) ([]models.Role, int64, error) {
	var roles []models.Role
	var total int64

	query := r.db.Model(&models.Role{})

	// Filter by name
	if name != "" {
		query = query.Where("name ILIKE ? OR display_name ILIKE ?", "%"+name+"%", "%"+name+"%")
	}

	// Count total
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// Get paginated data with Permissions preloaded
	err = query.Preload("Permissions").
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&roles).Error

	return roles, total, err
}

func (r *roleRepository) FindByID(id uint) (*models.Role, error) {
	var role models.Role
	err := r.db.Preload("Permissions").First(&role, id).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) FindByName(name string) (*models.Role, error) {
	var role models.Role
	err := r.db.Where("name = ?", name).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) Update(role *models.Role) error {
	return r.db.Save(role).Error
}

func (r *roleRepository) Delete(role *models.Role) error {
	return r.db.Delete(role).Error
}

func (r *roleRepository) CheckNameExists(name string, excludeID uint) (bool, error) {
	var count int64
	query := r.db.Model(&models.Role{}).Where("name = ?", name)

	if excludeID > 0 {
		query = query.Where("id != ?", excludeID)
	}

	err := query.Count(&count).Error
	return count > 0, err
}
