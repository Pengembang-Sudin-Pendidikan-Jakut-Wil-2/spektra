package main

import (
	"log"
	"spektra-backend/pkg"
	"spektra-backend/src/config"

	"gorm.io/gorm"
)

func main() {
	log.Println("🌱 Starting database seeding...")

	// Load config
	cfg := config.LoadConfig()

	// Connect to database
	db := pkg.ConnectDatabase(cfg)

	// Run seeders
	seedPermissions(db)
	seedRoles(db)
	seedRolePermissions(db)
	seedUsers(db)
	seedUserRoles(db)

	log.Println("✅ Database seeding completed!")
}

func seedPermissions(db *gorm.DB) {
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
		// Check if exists
		var count int64
		db.Raw("SELECT COUNT(*) FROM permissions_spektra WHERE name = ?", permission["name"]).Scan(&count)

		if count == 0 {
			err := db.Exec(`
				INSERT INTO permissions_spektra (name, display_name, description, group_name, created_at, updated_at)
				VALUES ($1, $2, $3, $4, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			`, permission["name"], permission["display_name"], permission["description"], permission["group_name"]).Error

			if err != nil {
				log.Printf("❌ Failed to create permission %s: %v", permission["name"], err)
			} else {
				log.Printf("✓ Created permission: %s", permission["name"])
			}
		} else {
			log.Printf("⚠ Permission %s already exists, skipping...", permission["name"])
		}
	}
}

func seedRoles(db *gorm.DB) {
	log.Println("👤 Seeding roles...")

	roles := []map[string]interface{}{
		{
			"name":         "ADMINISTRATOR",
			"display_name": "Administrator",
			"description":  "Full access to all system features",
		},
	}

	for _, role := range roles {
		// Check if exists
		var count int64
		db.Raw("SELECT COUNT(*) FROM roles_spektra WHERE name = ?", role["name"]).Scan(&count)

		if count == 0 {
			err := db.Exec(`
				INSERT INTO roles_spektra (name, display_name, description, created_at, updated_at)
				VALUES ($1, $2, $3, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			`, role["name"], role["display_name"], role["description"]).Error

			if err != nil {
				log.Printf("❌ Failed to create role %s: %v", role["name"], err)
			} else {
				log.Printf("✓ Created role: %s", role["name"])
			}
		} else {
			log.Printf("⚠ Role %s already exists, skipping...", role["name"])
		}
	}
}

func seedRolePermissions(db *gorm.DB) {
	log.Println("🔗 Seeding role permissions...")

	// Get ADMINISTRATOR role ID
	var roleID int64
	db.Raw("SELECT id FROM roles_spektra WHERE name = 'ADMINISTRATOR' LIMIT 1").Scan(&roleID)

	if roleID == 0 {
		log.Println("❌ ADMINISTRATOR role not found!")
		return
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
		db.Raw("SELECT COUNT(*) FROM role_permissions WHERE role_id = ? AND permission_id = ?", roleID, permID).Scan(&count)

		if count == 0 {
			err := db.Exec(`
				INSERT INTO role_permissions (role_id, permission_id, created_at)
				VALUES ($1, $2, CURRENT_TIMESTAMP)
			`, roleID, permID).Error

			if err != nil {
				log.Printf("❌ Failed to assign permission %s to ADMINISTRATOR: %v", permName, err)
			} else {
				log.Printf("✓ Assigned permission: %s → ADMINISTRATOR", permName)
			}
		} else {
			log.Printf("⚠ Permission %s already assigned to ADMINISTRATOR, skipping...", permName)
		}
	}
}

func seedUsers(db *gorm.DB) {
	log.Println("👨‍💼 Seeding users...")

	// Check if user exists
	var count int64
	db.Raw("SELECT COUNT(*) FROM users_spektra WHERE username = 'admin1234'").Scan(&count)

	if count > 0 {
		log.Println("⚠ User admin1234 already exists, skipping...")
		return
	}

	// Hash password
	hashedPassword, err := pkg.HashPassword("admin1234")
	if err != nil {
		log.Fatalf("❌ Failed to hash password: %v", err)
	}

	// Create user
	err = db.Exec(`
		INSERT INTO users_spektra (name, username, password, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	`, "SUPERADMIN", "admin1234", hashedPassword, true).Error

	if err != nil {
		log.Fatalf("❌ Failed to create user: %v", err)
	}

	log.Println("✓ Created user: admin1234 (SUPERADMIN)")
}

func seedUserRoles(db *gorm.DB) {
	log.Println("🔗 Seeding user roles...")

	// Get user ID
	var userID int64
	db.Raw("SELECT id FROM users_spektra WHERE username = 'admin1234' LIMIT 1").Scan(&userID)

	if userID == 0 {
		log.Println("❌ User admin1234 not found!")
		return
	}

	// Get role ID
	var roleID int64
	db.Raw("SELECT id FROM roles_spektra WHERE name = 'ADMINISTRATOR' LIMIT 1").Scan(&roleID)

	if roleID == 0 {
		log.Println("❌ ADMINISTRATOR role not found!")
		return
	}

	// Check if already assigned
	var count int64
	db.Raw("SELECT COUNT(*) FROM user_roles WHERE user_id = ? AND role_id = ?", userID, roleID).Scan(&count)

	if count == 0 {
		err := db.Exec(`
			INSERT INTO user_roles (user_id, role_id, created_at)
			VALUES ($1, $2, CURRENT_TIMESTAMP)
		`, userID, roleID).Error

		if err != nil {
			log.Fatalf("❌ Failed to assign role to user: %v", err)
		}

		log.Println("✓ Assigned role: ADMINISTRATOR → admin1234")
	} else {
		log.Println("⚠ Role ADMINISTRATOR already assigned to admin1234, skipping...")
	}
}
