package seeders

import (
	"log"

	"gorm.io/gorm"
)

type RolePermissionSeeder struct{}

func (s *RolePermissionSeeder) Seed(db *gorm.DB) error {
	log.Println("🔗 Seeding role permissions...")

	// Get ADMINISTRATOR role ID
	var roleID int64
	db.Raw("SELECT id FROM roles_spektra WHERE name = 'ADMINISTRATOR' LIMIT 1").Scan(&roleID)

	if roleID == 0 {
		log.Println("❌ ADMINISTRATOR role not found!")
		return nil
	}

	// Get all permission IDs
	permissions := []string{
		"READ_MASTER_DATA",
		"CREATE_MASTER_DATA",
		"UPDATE_MASTER_DATA",
		"DELETE_MASTER_DATA",
	}

	for _, permName := range permissions {
		var permID int64
		db.Raw("SELECT id FROM permissions_spektra WHERE name = ? LIMIT 1", permName).Scan(&permID)

		if permID == 0 {
			log.Printf("❌ Permission %s not found!", permName)
			continue
		}

		// Check if already assigned
		var count int64
		db.Raw("SELECT COUNT(*) FROM role_permissions_spektra WHERE role_id = ? AND permission_id = ?", roleID, permID).Scan(&count)

		if count == 0 {
			err := db.Exec(`
				INSERT INTO role_permissions_spektra (role_id, permission_id, created_at)
				VALUES ($1, $2, CURRENT_TIMESTAMP)
			`, roleID, permID).Error

			if err != nil {
				return err
			}
			log.Printf("✓ Assigned permission: %s → ADMINISTRATOR", permName)
		} else {
			log.Printf("⚠ Permission %s already assigned to ADMINISTRATOR", permName)
		}
	}

	return nil
}
