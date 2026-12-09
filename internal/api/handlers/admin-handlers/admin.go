package adminhandlers

import (
	adminservice "rate_books/internal/services/admin-service"
)

type AdminHandler struct {
	Admin *adminservice.AdminService
}
