package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"spektra-backend/pkg"
	"spektra-backend/src/config"

	"gorm.io/gorm"
)

func main() {
	if len(os.Args) < 2 {
		printHelp()
		return
	}

	command := os.Args[1]

	switch command {
	case "create":
		if len(os.Args) < 3 {
			log.Fatal("Usage: go run cmd/migrate/main.go create <migration_name>")
		}
		migrationName := os.Args[2]
		createMigration(migrationName)
	case "up":
		migrateUp()
	case "down":
		migrateDown()
	case "fresh":
		migrateFresh()
	case "status":
		migrateStatus()
	default:
		fmt.Printf("Unknown command: %s\n", command)
		printHelp()
	}
}

func createMigration(name string) {
	timestamp := time.Now().Format("20060102150405")
	filename := fmt.Sprintf("%s_%s.sql", timestamp, name)
	filepath := filepath.Join("src", "database", "migrations", filename)

	template := fmt.Sprintf(`-- Migration: %s
-- Created at: %s

-- ============================================
-- UP Migration
-- ============================================

-- Tulis SQL untuk membuat tabel/kolom di sini
-- Contoh:
-- CREATE TABLE users (
--     id BIGSERIAL PRIMARY KEY,
--     name VARCHAR(100) NOT NULL,
--     email VARCHAR(100) UNIQUE NOT NULL,
--     created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
--     updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
-- );


-- ============================================
-- DOWN Migration (untuk rollback)
-- ============================================

-- Tulis SQL untuk menghapus tabel/kolom di sini
-- Contoh:
-- DROP TABLE IF EXISTS users;
`, name, time.Now().Format("2006-01-02 15:04:05"))

	err := os.WriteFile(filepath, []byte(template), 0644)
	if err != nil {
		log.Fatalf("Failed to create migration file: %v", err)
	}

	fmt.Println("✅ Migration file created successfully!")
	fmt.Printf("📄 File: %s\n", filepath)
	fmt.Println("\nNext steps:")
	fmt.Println("1. Edit the migration file and add your SQL")
	fmt.Println("2. Run: go run cmd/migrate/main.go up")
}

func migrateUp() {
	cfg := config.LoadConfig()
	db := pkg.ConnectDatabase(cfg)

	// Create migrations table if not exists
	createMigrationsTable(db)

	// Get all migration files
	files, err := getMigrationFiles()
	if err != nil {
		log.Fatalf("Failed to read migration files: %v", err)
	}

	if len(files) == 0 {
		log.Println("⚠ No migration files found in src/database/migrations/")
		log.Println("Create one with: go run cmd/migrate/main.go create <name>")
		return
	}

	// Get already executed migrations
	executedMigrations := getExecutedMigrations(db)

	executed := 0
	for _, file := range files {
		migrationName := strings.TrimSuffix(file, ".sql")

		// Skip if already executed
		if contains(executedMigrations, migrationName) {
			continue
		}

		log.Printf("Running migration: %s", file)

		// Read and execute migration
		content, err := os.ReadFile(filepath.Join("src", "database", "migrations", file))
		if err != nil {
			log.Fatalf("Failed to read migration file: %v", err)
		}

		// Extract UP migration (before DOWN section)
		sqlContent := string(content)
		upSQL := extractUpSQL(sqlContent)

		if strings.TrimSpace(upSQL) == "" {
			log.Printf("⚠ Skipping empty migration: %s", file)
			continue
		}

		// Execute migration
		if err := db.Exec(upSQL).Error; err != nil {
			log.Fatalf("❌ Migration failed: %v", err)
		}

		// Record migration
		recordMigration(db, migrationName)

		log.Printf("✓ Migrated: %s", file)
		executed++
	}

	if executed == 0 {
		log.Println("✅ Nothing to migrate (all migrations already executed)")
	} else {
		log.Printf("✅ Successfully executed %d migration(s)", executed)
	}
}

func migrateDown() {
	cfg := config.LoadConfig()
	db := pkg.ConnectDatabase(cfg)

	// Get last executed migration
	var lastMigration struct {
		Migration string
	}

	err := db.Raw("SELECT migration FROM migrations_spektra ORDER BY id DESC LIMIT 1").Scan(&lastMigration).Error
	if err != nil || lastMigration.Migration == "" {
		log.Println("⚠ No migrations to rollback")
		return
	}

	log.Printf("Rolling back: %s", lastMigration.Migration)

	// Read migration file
	filename := lastMigration.Migration + ".sql"
	content, err := os.ReadFile(filepath.Join("src", "database", "migrations", filename))
	if err != nil {
		log.Fatalf("Failed to read migration file: %v", err)
	}

	// Extract DOWN migration
	sqlContent := string(content)
	downSQL := extractDownSQL(sqlContent)

	if strings.TrimSpace(downSQL) == "" {
		log.Fatal("❌ No DOWN migration found in file")
	}

	// Execute rollback
	if err := db.Exec(downSQL).Error; err != nil {
		log.Fatalf("❌ Rollback failed: %v", err)
	}

	// Remove migration record
	db.Exec("DELETE FROM migrations_spektra WHERE migration = ?", lastMigration.Migration)

	log.Println("✅ Rollback completed successfully")
}

func migrateFresh() {
	cfg := config.LoadConfig()
	db := pkg.ConnectDatabase(cfg)

	log.Println("⚠ WARNING: This will drop all tables and re-run all migrations!")
	log.Println("Dropping all tables...")

	// Get all tables
	var tables []string
	db.Raw("SELECT tablename FROM pg_tables WHERE schemaname = 'public'").Scan(&tables)

	for _, table := range tables {
		db.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s CASCADE", table))
	}

	log.Println("✓ All tables dropped")
	log.Println("Running migrations...")

	migrateUp()
}

func migrateStatus() {
	cfg := config.LoadConfig()
	db := pkg.ConnectDatabase(cfg)

	createMigrationsTable(db)

	files, _ := getMigrationFiles()
	executedMigrations := getExecutedMigrations(db)

	if len(files) == 0 {
		log.Println("⚠ No migration files found")
		return
	}

	fmt.Println("\nMigration Status:")
	fmt.Println("─────────────────────────────────────────────────────────")

	for _, file := range files {
		migrationName := strings.TrimSuffix(file, ".sql")
		status := "❌ PENDING"
		if contains(executedMigrations, migrationName) {
			status = "✅ EXECUTED"
		}
		fmt.Printf("%-50s %s\n", file, status)
	}

	fmt.Println("─────────────────────────────────────────────────────────")
	fmt.Printf("\nTotal: %d migrations (%d executed, %d pending)\n",
		len(files),
		len(executedMigrations),
		len(files)-len(executedMigrations))
}

// Helper functions

func createMigrationsTable(db *gorm.DB) {
	db.Exec(`
		CREATE TABLE IF NOT EXISTS migrations_spektra (
			id SERIAL PRIMARY KEY,
			migration VARCHAR(255) NOT NULL,
			executed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
}

func getMigrationFiles() ([]string, error) {
	files, err := os.ReadDir(filepath.Join("src", "database", "migrations"))
	if err != nil {
		return nil, err
	}

	var migrationFiles []string
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".sql") {
			migrationFiles = append(migrationFiles, file.Name())
		}
	}

	sort.Strings(migrationFiles)
	return migrationFiles, nil
}

func getExecutedMigrations(db *gorm.DB) []string {
	var migrations []string
	db.Raw("SELECT migration FROM migrations_spektra ORDER BY id").Scan(&migrations)
	return migrations
}

func recordMigration(db *gorm.DB, migration string) {
	db.Exec("INSERT INTO migrations_spektra (migration) VALUES (?)", migration)
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func extractUpSQL(content string) string {
	lines := strings.Split(content, "\n")
	var upSQL []string
	inUp := false
	inDown := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if strings.Contains(trimmed, "UP Migration") {
			inUp = true
			continue
		}

		if strings.Contains(trimmed, "DOWN Migration") {
			inDown = true
			inUp = false
			break
		}

		if inUp && !strings.HasPrefix(trimmed, "--") && trimmed != "" {
			upSQL = append(upSQL, line)
		}
	}

	if inDown {
		return strings.TrimSpace(strings.Join(upSQL, "\n"))
	}

	return strings.TrimSpace(content)
}

func extractDownSQL(content string) string {
	lines := strings.Split(content, "\n")
	var downSQL []string
	inDown := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if strings.Contains(trimmed, "DOWN Migration") {
			inDown = true
			continue
		}

		if inDown && !strings.HasPrefix(trimmed, "--") && trimmed != "" {
			downSQL = append(downSQL, line)
		}
	}

	return strings.TrimSpace(strings.Join(downSQL, "\n"))
}

func printHelp() {
	fmt.Println("SPEKTRA Migration Tool")
	fmt.Println("─────────────────────────────────────")
	fmt.Println("Usage: go run cmd/migrate/main.go [command]")
	fmt.Println()
	fmt.Println("Available Commands:")
	fmt.Println("  create <name>   Create a new migration file")
	fmt.Println("  up              Run all pending migrations")
	fmt.Println("  down            Rollback the last migration")
	fmt.Println("  fresh           Drop all tables and re-run migrations")
	fmt.Println("  status          Show migration status")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  go run cmd/migrate/main.go create create_users_table")
	fmt.Println("  go run cmd/migrate/main.go up")
	fmt.Println("  go run cmd/migrate/main.go down")
	fmt.Println("  go run cmd/migrate/main.go status")
}
