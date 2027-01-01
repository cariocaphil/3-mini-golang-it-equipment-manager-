package equipment

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListEndpointReturnsInventory(t *testing.T) {
	db := openTestDB(t)
	if _, err := Seed(db); err != nil {
		t.Fatalf("seed: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/equipment", nil)
	rec := httptest.NewRecorder()
	NewMux(db).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/equipment status = %d, want %d", rec.Code, http.StatusOK)
	}

	var items []Equipment
	if err := json.Unmarshal(rec.Body.Bytes(), &items); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if len(items) != len(SampleEquipment) {
		t.Fatalf("GET /api/equipment returned %d items, want %d", len(items), len(SampleEquipment))
	}
}

func TestBorrowAndReturnEndpointsAreRegistered(t *testing.T) {
	db := openTestDB(t)
	if _, err := Seed(db); err != nil {
		t.Fatalf("seed: %v", err)
	}
	mux := NewMux(db)

	borrowReq := httptest.NewRequest(http.MethodPut, "/api/equipment/1/borrow", bytes.NewBufferString(`{"firstName":"Ada","lastName":"Lovelace"}`))
	borrowReq.Header.Set("Content-Type", "application/json")
	borrowRec := httptest.NewRecorder()
	mux.ServeHTTP(borrowRec, borrowReq)
	if borrowRec.Code == http.StatusNotFound {
		t.Fatal("PUT /api/equipment/{id}/borrow is not registered")
	}
	if borrowRec.Code != http.StatusNotImplemented {
		t.Fatalf("PUT /api/equipment/{id}/borrow status = %d, want %d until PR #1", borrowRec.Code, http.StatusNotImplemented)
	}

	returnReq := httptest.NewRequest(http.MethodPut, "/api/equipment/1/return", nil)
	returnRec := httptest.NewRecorder()
	mux.ServeHTTP(returnRec, returnReq)
	if returnRec.Code == http.StatusNotFound {
		t.Fatal("PUT /api/equipment/{id}/return is not registered")
	}
	if returnRec.Code != http.StatusNotImplemented {
		t.Fatalf("PUT /api/equipment/{id}/return status = %d, want %d until PR #1", returnRec.Code, http.StatusNotImplemented)
	}
}

// TestBorrowEquipmentUpdatesAvailabilityAndBorrower is expected to fail in PR #0.
// Borrowing is intentionally unimplemented; PR #1 should make this test pass.
func TestBorrowEquipmentUpdatesAvailabilityAndBorrower(t *testing.T) {
	db := openTestDB(t)
	if _, err := Seed(db); err != nil {
		t.Fatalf("seed: %v", err)
	}

	body := bytes.NewBufferString(`{"firstName":"Ada","lastName":"Lovelace"}`)
	req := httptest.NewRequest(http.MethodPut, "/api/equipment/1/borrow", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	NewMux(db).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("borrow status = %d, want %d", rec.Code, http.StatusOK)
	}

	items, err := List(db)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	item := findByID(t, items, 1)
	if item.Available {
		t.Fatal("borrowed equipment is still available")
	}
	if item.BorrowerFirstName == nil || *item.BorrowerFirstName != "Ada" {
		t.Fatalf("borrowerFirstName = %v, want Ada", item.BorrowerFirstName)
	}
	if item.BorrowerLastName == nil || *item.BorrowerLastName != "Lovelace" {
		t.Fatalf("borrowerLastName = %v, want Lovelace", item.BorrowerLastName)
	}
	if item.BorrowedAt == nil || *item.BorrowedAt == "" {
		t.Fatal("borrowedAt was not set")
	}
}

// TestReturnEquipmentClearsBorrowerAndSetsReturnDate is expected to fail in PR #0.
// Returning is intentionally unimplemented; PR #1 should make this test pass.
func TestReturnEquipmentClearsBorrowerAndSetsReturnDate(t *testing.T) {
	db := openTestDB(t)
	_, err := db.Exec(`
		INSERT INTO equipment (name, category, available, borrower_first_name, borrower_last_name, borrowed_at)
		VALUES ('Dell Latitude 7450', 'Ordinateur portable', 0, 'Ada', 'Lovelace', '2026-12-15')
	`)
	if err != nil {
		t.Fatalf("insert borrowed equipment: %v", err)
	}

	req := httptest.NewRequest(http.MethodPut, "/api/equipment/1/return", nil)
	rec := httptest.NewRecorder()
	NewMux(db).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("return status = %d, want %d", rec.Code, http.StatusOK)
	}

	items, err := List(db)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	item := findByID(t, items, 1)
	if !item.Available {
		t.Fatal("returned equipment is still borrowed")
	}
	if item.BorrowerFirstName != nil || item.BorrowerLastName != nil || item.BorrowedAt != nil {
		t.Fatalf("borrower fields were not cleared: %+v", item)
	}
	if item.LastReturnedAt == nil || *item.LastReturnedAt == "" {
		t.Fatal("lastReturnedAt was not set")
	}
}

func findByID(t *testing.T, items []Equipment, id int64) Equipment {
	t.Helper()
	for _, item := range items {
		if item.ID == id {
			return item
		}
	}
	t.Fatalf("equipment %d not found", id)
	return Equipment{}
}
