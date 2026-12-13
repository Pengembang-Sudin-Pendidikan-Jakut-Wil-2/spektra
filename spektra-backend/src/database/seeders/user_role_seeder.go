package seeders

import (
	"log"

	"gorm.io/gorm"
)

type UserRoleSeeder struct{}

func (s *UserRoleSeeder) Seed(db *gorm.DB) error {
	log.Println("🔗 Seeding user roles...")

	// Get user ID
	var userID int64
	db.Raw("SELECT id FROM users_spektra WHERE username = 'admin1234' LIMIT 1").Scan(&userID)

	if userID == 0 {
		log.Println("❌ User admin1234 not found!")
		return nil
	}

	// Get role ID
	var roleID int64
	db.Raw("SELECT id FROM roles_spektra WHERE name = 'ADMINISTRATOR' LIMIT 1").Scan(&roleID)

	if roleID == 0 {
		log.Println("❌ ADMINISTRATOR role not found!")
		return nil
	}

	// Check if already assigned
	var count int64
	db.Raw("SELECT COUNT(*) FROM user_roles_spektra WHERE user_id = ? AND role_id = ?", userID, roleID).Scan(&count)

	if count == 0 {
		err := db.Exec(`
			INSERT INTO user_roles_spektra (user_id, role_id, created_at)
			VALUES ($1, $2, CURRENT_TIMESTAMP)
		`, userID, roleID).Error

		if err != nil {
			return err
		}

		log.Println("✓ Assigned role: ADMINISTRATOR → admin1234")
	} else {
		log.Println("⚠ Role ADMINISTRATOR already assigned to admin1234")
	}

	return nil
}
