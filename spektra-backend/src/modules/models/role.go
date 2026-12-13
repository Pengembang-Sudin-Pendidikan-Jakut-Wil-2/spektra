package models

import (
	"time"

	"gorm.io/gorm"
)

type Role struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	Name        string    `gorm:"type:varchar(50);uniqueIndex;not null" json:"name"`
	DisplayName string    `gorm:"type:varchar(100);not null" json:"display_name"`
	Description string    `gorm:"type:text" json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// Relations
	Permissions []Permission `gorm:"many2many:role_permissions_spektra;" json:"permissions,omitempty"`
	Users       []User       `gorm:"many2many:user_roles_spektra;" json:"users,omitempty"`
}

func (Role) TableName() string {
	return "roles_spektra"
}

// HasPermission checks if role has a specific permission
func (r *Role) HasPermission(db *gorm.DB, permissionName string) bool {
	var count int64

	db.Table("permissions_spektra").
		Joins("JOIN role_permissions_spektra ON role_permissions_spektra.permission_id = permissions_spektra.id").
		Where("role_permissions_spektra.role_id = ? AND permissions_spektra.name = ?", r.ID, permissionName).
		Count(&count)

	return count > 0
}

// AssignPermission assigns a permission to role
func (r *Role) AssignPermission(db *gorm.DB, permissionID uint) error {
	return db.Exec(`
		INSERT INTO role_permissions_spektra (role_id, permission_id, created_at)
		VALUES (?, ?, ?)
		ON CONFLICT (role_id, permission_id) DO NOTHING
	`, r.ID, permissionID, time.Now()).Error
}

// RemovePermission removes a permission from role
func (r *Role) RemovePermission(db *gorm.DB, permissionID uint) error {
	return db.Exec(`
		DELETE FROM role_permissions_spektra 
		WHERE role_id = ? AND permission_id = ?
	`, r.ID, permissionID).Error
}

// SyncPermissions syncs role's permissions (replace all)
func (r *Role) SyncPermissions(db *gorm.DB, permissionIDs []uint) error {
	// Start transaction
	tx := db.Begin()

	// Delete all existing permissions
	if err := tx.Exec("DELETE FROM role_permissions_spektra WHERE role_id = ?", r.ID).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Insert new permissions
	for _, permID := range permissionIDs {
		if err := tx.Exec(`
			INSERT INTO role_permissions_spektra (role_id, permission_id, created_at)
			VALUES (?, ?, ?)
		`, r.ID, permID, time.Now()).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit().Error
}
