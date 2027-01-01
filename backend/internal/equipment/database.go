package equipment

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS equipment (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	category TEXT NOT NULL,
	available INTEGER NOT NULL DEFAULT 1,
	borrower_first_name TEXT,
	borrower_last_name TEXT,
	borrowed_at TEXT,
	last_returned_at TEXT
);
`

// SampleEquipment is the development inventory inserted by the seed command.
var SampleEquipment = []Equipment{
	{Name: "Dell Latitude 7450", Category: "Ordinateur portable", Available: true, LastReturnedAt: strPtr("2026-11-18")},
	{Name: "LG UltraFine 27\"", Category: "Écran", Available: true},
	{Name: "Logitech MX Keys", Category: "Clavier", Available: true, LastReturnedAt: strPtr("2026-12-02")},
	{Name: "Jabra Evolve2 65", Category: "Casque", Available: true},
}

func strPtr(value string) *string {
	return &value
}

// Open opens a SQLite database, creating parent directories when needed.
func Open(path string) (*sql.DB, error) {
	if path != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, fmt.Errorf("create database directory: %w", err)
		}
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	return db, nil
}

// Init creates the equipment table when it does not already exist.
func Init(db *sql.DB) error {
	if _, err := db.Exec(schema); err != nil {
		return fmt.Errorf("create equipment table: %w", err)
	}
	return nil
}

// List returns the inventory ordered by category, then name.
func List(db *sql.DB) ([]Equipment, error) {
	rows, err := db.Query(`
		SELECT id, name, category, available, borrower_first_name, borrower_last_name, borrowed_at, last_returned_at
		FROM equipment
		ORDER BY category, name
	`)
	if err != nil {
		return nil, fmt.Errorf("list equipment: %w", err)
	}
	defer rows.Close()

	items := make([]Equipment, 0)
	for rows.Next() {
		item, err := scanEquipment(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate equipment: %w", err)
	}
	return items, nil
}

// Seed inserts the sample inventory when the table is empty.
// Existing rows are left unchanged.
func Seed(db *sql.DB) (int, error) {
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM equipment`).Scan(&count); err != nil {
		return 0, fmt.Errorf("count equipment: %w", err)
	}
	if count > 0 {
		return 0, nil
	}

	inserted := 0
	for _, item := range SampleEquipment {
		_, err := db.Exec(`
			INSERT INTO equipment (name, category, available, borrower_first_name, borrower_last_name, borrowed_at, last_returned_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)
		`, item.Name, item.Category, boolToInt(item.Available), item.BorrowerFirstName, item.BorrowerLastName, item.BorrowedAt, item.LastReturnedAt)
		if err != nil {
			return inserted, fmt.Errorf("insert sample equipment: %w", err)
		}
		inserted++
	}
	return inserted, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanEquipment(row scanner) (Equipment, error) {
	var (
		item      Equipment
		available int
	)
	err := row.Scan(
		&item.ID,
		&item.Name,
		&item.Category,
		&available,
		&item.BorrowerFirstName,
		&item.BorrowerLastName,
		&item.BorrowedAt,
		&item.LastReturnedAt,
	)
	if err != nil {
		return Equipment{}, fmt.Errorf("scan equipment: %w", err)
	}
	item.Available = available != 0
	return item, nil
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
