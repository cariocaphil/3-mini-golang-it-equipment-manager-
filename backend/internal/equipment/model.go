package equipment

// Equipment is the persisted inventory item and the JSON representation
// returned by GET /api/equipment.
type Equipment struct {
	ID                int64   `json:"id"`
	Name              string  `json:"name"`
	Category          string  `json:"category"`
	Available         bool    `json:"available"`
	BorrowerFirstName *string `json:"borrowerFirstName"`
	BorrowerLastName  *string `json:"borrowerLastName"`
	BorrowedAt        *string `json:"borrowedAt"`
	LastReturnedAt    *string `json:"lastReturnedAt"`
}

// BorrowRequest is the JSON body expected by PUT /api/equipment/{id}/borrow.
type BorrowRequest struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
}
