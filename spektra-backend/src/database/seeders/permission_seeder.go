package seeders

import (
	"log"

	"gorm.io/gorm"
)

type PermissionSeeder struct{}

func (s *PermissionSeeder) Seed(db *gorm.DB) error {
	log.Println("📋 Seeding permissions...")

	permissions := []map[string]interface{}{
		{
			"name":         "READ_MASTER_DATA",
			"display_name": "Read Master Data",
			"description":  "Permission to read/view master data",
			"group_name":   "master_data",
		},
		{
			"name":         "CREATE_MASTER_DATA",
			"display_name": "Create Master Data",
			"description":  "Permission to create new master data",
			"group_name":   "master_data",
		},
		{
			"name":         "UPDATE_MASTER_DATA",
			"display_name": "Update Master Data",
			"description":  "Permission to update existing master data",
			"group_name":   "master_data",
		},
		{
			"name":         "DELETE_MASTER_DATA",
			"display_name": "Delete Master Data",
			"description":  "Permission to delete master data",
			"group_name":   "master_data",
		},
	}

	for _, permission := range permissions {
		var count int64
		db.Raw("SELECT COUNT(*) FROM permissions_spektra WHERE name = ?", permission["name"]).Scan(&count)

		if count == 0 {
			err := db.Exec(`
				INSERT INTO permissions_spektra (name, display_name, description, group_name, created_at, updated_at)
				VALUES ($1, $2, $3, $4, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			`, permission["name"], permission["display_name"], permission["description"], permission["group_name"]).Error

			if err != nil {
				return err
			}
			log.Printf("✓ Created permission: %s", permission["name"])
		} else {
			log.Printf("⚠ Permission %s already exists", permission["name"])
		}
	}

	return nil
}
