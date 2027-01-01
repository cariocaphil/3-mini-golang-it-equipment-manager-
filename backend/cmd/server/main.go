package main

import (
	"log"
	"net/http"
	"os"

	"github.com/cariocaphil/p3-mini-golang-it-equipment-manager/backend/internal/equipment"
)

func main() {
	dbPath := envOrDefault("EQUIPIT_DB", "data/equipit.db")
	addr := envOrDefault("EQUIPIT_ADDR", ":8080")

	db, err := equipment.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := equipment.Init(db); err != nil {
		log.Fatal(err)
	}

	log.Printf("EquipIT API listening on %s (database %s)", addr, dbPath)
	if err := http.ListenAndServe(addr, equipment.NewMux(db)); err != nil {
		log.Fatal(err)
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
