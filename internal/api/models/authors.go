package models

import "github.com/google/uuid"

type Author struct {
	Id       uuid.UUID `json:"author_id"`
	Surname  string    `json:"surname"`
	Name     string    `json:"name"`
	Country  string    `json:"country"`
	YearBorn int       `json:"year_born"`
}

type AuthorCreate struct {
	Author
	Description string `json:"description"`
}

type GetTopAuthor struct {
	Author
	SummaryBooks int `json:"sum_books"`
}

type AuthorUpdate struct {
	Id          uuid.UUID `json:"author_id"`
	Surname     *string   `json:"surname"`
	Name        *string   `json:"name"`
	Country     *string   `json:"country"`
	YearBorn    *int      `json:"year_born"`
	Description *string   `json:"description"`
}
