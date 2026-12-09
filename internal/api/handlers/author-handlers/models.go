package authorhandlers

type AuthorRequest struct {
	FirstName  string  `json:"first_name" example:"Лев"`
	LastName   string  `json:"last_name" example:"Толстой"`
	MiddleName *string `json:"middle_name" example:"Николаевич"`
	BirthDate  *string `json:"birth_date" example:"1828-09-09"`
	Country    *string `json:"country" example:"Россия"`
	Bio        *string `json:"bio" example:"Русский писатель"`
}

type MergeRequest struct {
	PrimaryAuthorID   string `json:"primary_author_id" example:"6f1c2b9e-1a2b-4c3d-8e4f-0123456789ab"`
	DuplicateAuthorID string `json:"duplicate_author_id" example:"7a2c3b9e-1a2b-4c3d-8e4f-0123456789ab"`
}
