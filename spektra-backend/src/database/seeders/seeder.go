package seeders

import (
	"gorm.io/gorm"
)

// Seeder interface
type Seeder interface {
	Seed(db *gorm.DB) error
}

// GetSeeders returns all seeders in order
func GetSeeders() []Seeder {
	return []Seeder{
		&PermissionSeeder{},
		&RoleSeeder{},
		&RolePermissionSeeder{},
		&UserSeeder{},
		&UserRoleSeeder{},
	}
}
