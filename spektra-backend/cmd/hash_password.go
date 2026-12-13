package main

import (
	"fmt"
	"log"
	"os"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Usage: go run cmd/hash_password.go <password>")
	}

	password := os.Args[1]

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("Failed to hash password: %v", err)
	}

	fmt.Println("Password:", password)
	fmt.Println("Hashed:", string(hashedPassword))
	fmt.Println("\nCopy hashed password di atas ke seeder file!")
}
