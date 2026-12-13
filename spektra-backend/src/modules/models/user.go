package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	Name      string         `gorm:"type:varchar(100);not null" json:"name"`
	Username  string         `gorm:"type:varchar(50);uniqueIndex;not null" json:"username"`
	Password  string         `gorm:"type:varchar(255);not null" json:"-"`
	IsActive  bool           `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Roles []Role `gorm:"many2many:user_roles_spektra;" json:"roles,omitempty"`
}

func (User) TableName() string {
	return "users_spektra"
}

// GetPermissions returns all permissions from user's roles
func (u *User) GetPermissions(db *gorm.DB) ([]Permission, error) {
	var permissions []Permission

	err := db.Table("permissions_spektra").
		Distinct().
		Joins("JOIN role_permissions_spektra ON role_permissions_spektra.permission_id = permissions_spektra.id").
		Joins("JOIN user_roles_spektra ON user_roles_spektra.role_id = role_permissions_spektra.role_id").
		Where("user_roles_spektra.user_id = ?", u.ID).
		Find(&permissions).Error

	return permissions, err
}

// HasPermission checks if user has a specific permission
func (u *User) HasPermission(db *gorm.DB, permissionName string) bool {
	var count int64

	db.Table("permissions_spektra").
		Joins("JOIN role_permissions_spektra ON role_permissions_spektra.permission_id = permissions_spektra.id").
		Joins("JOIN user_roles_spektra ON user_roles_spektra.role_id = role_permissions_spektra.role_id").
		Where("user_roles_spektra.user_id = ? AND permissions_spektra.name = ?", u.ID, permissionName).
		Count(&count)

	return count > 0
}

// HasRole checks if user has a specific role
func (u *User) HasRole(db *gorm.DB, roleName string) bool {
	var count int64

	db.Table("roles_spektra").
		Joins("JOIN user_roles_spektra ON user_roles_spektra.role_id = roles_spektra.id").
		Where("user_roles_spektra.user_id = ? AND roles_spektra.name = ?", u.ID, roleName).
		Count(&count)

	return count > 0
}

// AssignRole assigns a role to user
func (u *User) AssignRole(db *gorm.DB, roleID uint) error {
	return db.Exec(`
		INSERT INTO user_roles_spektra (user_id, role_id, created_at)
		VALUES (?, ?, ?)
		ON CONFLICT (user_id, role_id) DO NOTHING
	`, u.ID, roleID, time.Now()).Error
}

// RemoveRole removes a role from user
func (u *User) RemoveRole(db *gorm.DB, roleID uint) error {
	return db.Exec(`
		DELETE FROM user_roles_spektra 
		WHERE user_id = ? AND role_id = ?
	`, u.ID, roleID).Error
}
