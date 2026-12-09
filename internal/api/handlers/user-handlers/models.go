package userhandlers

type UpdateMeRequest struct {
	Username  *string `json:"username" example:"reader"`
	Email     *string `json:"email" example:"reader@example.com"`
	BirthDate *string `json:"birth_date" example:"1990-01-01"`
}

type DeleteMeRequest struct {
	Password string `json:"password" example:"secret123"`
}
