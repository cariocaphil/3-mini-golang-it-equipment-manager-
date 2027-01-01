package equipment

import (
	"database/sql"
	"encoding/json"
	"path/filepath"
	"testing"
)

func TestInitCreatesEquipmentTable(t *testing.T) {
	db := openTestDB(t)

	var name string
	err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'equipment'`).Scan(&name)
	if err != nil {
		t.Fatalf("equipment table was not created: %v", err)
	}
}

func TestListReturnsPersistedEquipment(t *testing.T) {
	db := openTestDB(t)

	inserted, err := Seed(db)
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	if inserted != len(SampleEquipment) {
		t.Fatalf("inserted %d items, want %d", inserted, len(SampleEquipment))
	}

	items, err := List(db)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(items) != len(SampleEquipment) {
		t.Fatalf("listed %d items, want %d", len(items), len(SampleEquipment))
	}
	if items[0].Name == "" || items[0].Category == "" {
		t.Fatalf("listed equipment is missing name or category: %+v", items[0])
	}
}

func TestSeedDoesNotDuplicateExistingInventory(t *testing.T) {
	db := openTestDB(t)

	if _, err := Seed(db); err != nil {
		t.Fatalf("first seed: %v", err)
	}
	inserted, err := Seed(db)
	if err != nil {
		t.Fatalf("second seed: %v", err)
	}
	if inserted != 0 {
		t.Fatalf("second seed inserted %d items, want 0", inserted)
	}
}

func TestEquipmentJSONUsesJavaFieldNamesAndNulls(t *testing.T) {
	item := Equipment{
		ID:        1,
		Name:      "Dell Latitude 7450",
		Category:  "Ordinateur portable",
		Available: true,
	}

	payload, err := json.Marshal(item)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	for _, field := range []string{"id", "name", "category", "available", "borrowerFirstName", "borrowerLastName", "borrowedAt", "lastReturnedAt"} {
		if _, ok := decoded[field]; !ok {
			t.Errorf("missing JSON field %q in %s", field, payload)
		}
	}
	for _, field := range []string{"borrowerFirstName", "borrowerLastName", "borrowedAt", "lastReturnedAt"} {
		if decoded[field] != nil {
			t.Errorf("field %q = %#v, want null", field, decoded[field])
		}
	}
}

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()

	path := filepath.Join(t.TempDir(), "equipit-test.db")
	db, err := Open(path)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if err := Init(db); err != nil {
		t.Fatalf("init test database: %v", err)
	}
	return db
}
