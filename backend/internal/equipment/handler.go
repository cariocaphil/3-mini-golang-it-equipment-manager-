package equipment

import (
	"database/sql"
	"encoding/json"
	"net/http"
)

// NewMux registers the equipment HTTP endpoints.
func NewMux(db *sql.DB) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/equipment", listHandler(db))
	mux.HandleFunc("PUT /api/equipment/{id}/borrow", borrowHandler)
	mux.HandleFunc("PUT /api/equipment/{id}/return", returnHandler)
	return mux
}

func listHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		items, err := List(db)
		if err != nil {
			http.Error(w, "failed to list equipment", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, items)
	}
}

func borrowHandler(w http.ResponseWriter, r *http.Request) {
	// TODO: implement equipment borrowing, including availability checks,
	// borrower name validation, state transitions and persistence.
	http.Error(w, "borrowing is not implemented", http.StatusNotImplemented)
}

func returnHandler(w http.ResponseWriter, r *http.Request) {
	// TODO: implement equipment returning, including availability checks,
	// state transitions and persistence.
	http.Error(w, "returning is not implemented", http.StatusNotImplemented)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
