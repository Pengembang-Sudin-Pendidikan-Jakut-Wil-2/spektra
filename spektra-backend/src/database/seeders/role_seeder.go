package seeders

import (
	"log"

	"gorm.io/gorm"
)

type RoleSeeder struct{}

func (s *RoleSeeder) Seed(db *gorm.DB) error {
	log.Println("👤 Seeding roles...")

	roles := []map[string]interface{}{
		{
			"name":         "ADMINISTRATOR",
			"display_name": "Administrator",
			"description":  "Full access to all system features",
		},
	}

	for _, role := range roles {
		var count int64
		db.Raw("SELECT COUNT(*) FROM roles_spektra WHERE name = ?", role["name"]).Scan(&count)

		if count == 0 {
			err := db.Exec(`
				INSERT INTO roles_spektra (name, display_name, description, created_at, updated_at)
				VALUES ($1, $2, $3, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			`, role["name"], role["display_name"], role["description"]).Error

			if err != nil {
				return err
			}
			log.Printf("✓ Created role: %s", role["name"])
		} else {
			log.Printf("⚠ Role %s already exists", role["name"])
		}
	}

	return nil
}
