package authhandlers

type RegisterRequest struct {
	Username        string `json:"username" example:"reader"`
	Email           string `json:"email" example:"reader@example.com"`
	Password        string `json:"password" example:"secret123"`
	ConfirmPassword string `json:"confirm_password" example:"secret123"`
}

type LoginRequest struct {
	Email    string `json:"email" example:"reader@example.com"`
	Password string `json:"password" example:"secret123"`
}

type ChangePasswordRequest struct {
	OldPassword     string `json:"old_password" example:"old-secret-1"`
	NewPassword     string `json:"new_password" example:"new-secret-2"`
	ConfirmPassword string `json:"confirm_password" example:"new-secret-2"`
}
