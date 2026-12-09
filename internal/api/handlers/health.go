package handlers

import (
	"context"
	"net/http"
	"rate_books/internal/api/handlers/helpers"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type HealthHandler struct {
	pool *pgxpool.Pool
}

func NewHealthHandler(pool *pgxpool.Pool) *HealthHandler {
	return &HealthHandler{pool: pool}
}

// Health проверяет состояние сервиса и БД.
//
// @Summary      Проверка здоровья
// @Tags         Health
// @Produce      json
// @Success      200  {object}  HealthResponse
// @Router       /health [get]
func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	dbStatus := "ok"
	if h.pool != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := h.pool.Ping(ctx); err != nil {
			dbStatus = "fail"
		}
	}
	helpers.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "db": dbStatus})
}
