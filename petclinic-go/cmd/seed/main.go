package main

import (
	"log"
	"os"

	"petclinic-go/internal/db"
	"petclinic-go/internal/seed"
)

func main() {
	dbPath := os.Getenv("DATABASE_PATH")
	if dbPath == "" {
		dbPath = "data/petclinic.db"
	}
	database, err := db.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	if err := seed.Reset(database); err != nil {
		log.Fatal(err)
	}
	log.Println("Database reset to the controlled PetClinic v1.0.0 fixture.")
}
