package main

import (
	"log"
	"spektra-backend/pkg"
	"spektra-backend/src/config"
	"spektra-backend/src/database/seeders"
)

func main() {
	log.Println("🌱 Starting database seeding...")

	// Load config
	cfg := config.LoadConfig()

	// Connect to database
	db := pkg.ConnectDatabase(cfg)

	// Run all seeders
	allSeeders := seeders.GetSeeders()
	
	for _, seeder := range allSeeders {
		if err := seeder.Seed(db); err != nil {
			log.Fatalf("❌ Seeder failed: %v", err)
		}
	}

	log.Println("✅ Database seeding completed!")
}
