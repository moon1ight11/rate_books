package authorsservice

import "github.com/google/uuid"

type CreateAuthorInput struct {
	FirstName  string
	LastName   string
	MiddleName *string
	BirthDate  *string
	Country    *string
	Bio        *string
}

type MergeInput struct {
	PrimaryID   uuid.UUID
	DuplicateID uuid.UUID
}

type MergeResult struct {
	PrimaryAuthorID uuid.UUID `json:"primary_author_id"`
	BooksMoved      int       `json:"books_moved"`
	BooksMerged     int       `json:"books_merged"`
}
