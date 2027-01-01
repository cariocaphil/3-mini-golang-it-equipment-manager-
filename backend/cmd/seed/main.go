package main

import (
	"log"
	"os"

	"github.com/cariocaphil/p3-mini-golang-it-equipment-manager/backend/internal/equipment"
)

func main() {
	dbPath := envOrDefault("EQUIPIT_DB", "data/equipit.db")

	db, err := equipment.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := equipment.Init(db); err != nil {
		log.Fatal(err)
	}

	inserted, err := equipment.Seed(db)
	if err != nil {
		log.Fatal(err)
	}
	if inserted == 0 {
		log.Printf("sample data skipped: %s already contains equipment", dbPath)
		return
	}
	log.Printf("inserted %d sample equipment items into %s", inserted, dbPath)
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
