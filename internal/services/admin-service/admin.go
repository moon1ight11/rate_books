package adminservice

import "rate_books/internal/repos/stats"

type AdminService struct {
	stats stats.StatsRepo
}

func NewAdminService(stats stats.StatsRepo) *AdminService {
	return &AdminService{stats: stats}
}
