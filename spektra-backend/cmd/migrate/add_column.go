package main

// Example usage untuk add column manual jika butuh:
// go run cmd/migrate/add_column.go

// Tapi lebih baik pakai AutoMigrate dengan update model
// GORM akan otomatis detect perubahan model dan add column

// Contoh:
// 1. Tambah field baru di model
// 2. Run: go run cmd/migrate/main.go up
// GORM akan otomatis tambah column baru
