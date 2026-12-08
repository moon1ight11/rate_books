package handlers

import (
	"net/http"
	adminservice "rate_books/internal/services/admin-service"
)

type AdminHandler struct {
	Admin *adminservice.AdminService
}

// Stats возвращает агрегированную статистику (только администратор).
//
// @Summary      Статистика приложения
// @Tags         Admin
// @Produce      json
// @Security     CookieAuth
// @Success      200  {object}  AdminStatsResponse
// @Failure      401  {object}  ErrorResponse
// @Failure      403  {object}  ErrorResponse
// @Router       /api/admin/stats [get]
func (h *AdminHandler) Stats(w http.ResponseWriter, r *http.Request) {
	s, err := h.Admin.Stats(r.Context())
	if err != nil {
		WriteErr(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{
		"total_users":      s.TotalUsers,
		"total_books":      s.TotalBooks,
		"total_authors":    s.TotalAuthors,
		"total_genres":     s.TotalGenres,
		"total_user_books": s.TotalUserBooks,
	})
}
