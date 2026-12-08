package adminservice

import (
	"context"
	"rate_books/internal/repos/stats"
)

func (s *AdminService) Stats(ctx context.Context) (*stats.AdminStats, error) {
	return s.stats.GetAdminStats(ctx)
}
