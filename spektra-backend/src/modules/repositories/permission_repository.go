package repositories

import (
	"spektra-backend/src/modules/models"

	"gorm.io/gorm"
)

type PermissionRepository interface {
	Create(permission *models.Permission) error
	FindAll(limit, offset int, name, groupName string) ([]models.Permission, int64, error)
	FindByID(id uint) (*models.Permission, error)
	FindByName(name string) (*models.Permission, error)
	Update(permission *models.Permission) error
	Delete(permission *models.Permission) error
	CheckNameExists(name string, excludeID uint) (bool, error)
}

type permissionRepository struct {
	db *gorm.DB
}

func NewPermissionRepository(db *gorm.DB) PermissionRepository {
	return &permissionRepository{db: db}
}

func (r *permissionRepository) Create(permission *models.Permission) error {
	return r.db.Create(permission).Error
}

func (r *permissionRepository) FindAll(limit, offset int, name, groupName string) ([]models.Permission, int64, error) {
	var permissions []models.Permission
	var total int64

	query := r.db.Model(&models.Permission{})

	// Filter by name
	if name != "" {
		query = query.Where("name ILIKE ? OR display_name ILIKE ?", "%"+name+"%", "%"+name+"%")
	}

	// Filter by group_name
	if groupName != "" {
		query = query.Where("group_name ILIKE ?", "%"+groupName+"%")
	}

	// Count total
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// Get paginated data
	err = query.Limit(limit).
		Offset(offset).
		Order("group_name ASC, name ASC").
		Find(&permissions).Error

	return permissions, total, err
}

func (r *permissionRepository) FindByID(id uint) (*models.Permission, error) {
	var permission models.Permission
	err := r.db.First(&permission, id).Error
	if err != nil {
		return nil, err
	}
	return &permission, nil
}

func (r *permissionRepository) FindByName(name string) (*models.Permission, error) {
	var permission models.Permission
	err := r.db.Where("name = ?", name).First(&permission).Error
	if err != nil {
		return nil, err
	}
	return &permission, nil
}

func (r *permissionRepository) Update(permission *models.Permission) error {
	return r.db.Save(permission).Error
}

func (r *permissionRepository) Delete(permission *models.Permission) error {
	return r.db.Delete(permission).Error
}

func (r *permissionRepository) CheckNameExists(name string, excludeID uint) (bool, error) {
	var count int64
	query := r.db.Model(&models.Permission{}).Where("name = ?", name)

	if excludeID > 0 {
		query = query.Where("id != ?", excludeID)
	}

	err := query.Count(&count).Error
	return count > 0, err
}
