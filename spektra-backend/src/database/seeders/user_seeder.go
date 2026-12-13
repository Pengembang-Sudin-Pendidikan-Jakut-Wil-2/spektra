package seeders

import (
	"log"
	"spektra-backend/pkg"

	"gorm.io/gorm"
)

type UserSeeder struct{}

func (s *UserSeeder) Seed(db *gorm.DB) error {
	log.Println("👨‍💼 Seeding users...")

	// Check if user exists
	var count int64
	db.Raw("SELECT COUNT(*) FROM users_spektra WHERE username = 'admin1234'").Scan(&count)

	if count > 0 {
		log.Println("⚠ User admin1234 already exists")
		return nil
	}

	// Hash password
	hashedPassword, err := pkg.HashPassword("admin1234")
	if err != nil {
		return err
	}

	// Create user
	err = db.Exec(`
		INSERT INTO users_spektra (name, username, password, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	`, "SUPERADMIN", "admin1234", hashedPassword, true).Error

	if err != nil {
		return err
	}

	log.Println("✓ Created user: admin1234 (SUPERADMIN)")
	return nil
}
