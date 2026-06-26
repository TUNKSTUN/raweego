package usecase

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type AdminService struct {
	db *sql.DB
}

func NewAdminService(db *sql.DB) *AdminService {
	return &AdminService{db: db}
}

// Analytics represents high-level metrics for the dashboard
type Analytics struct {
	TotalUsers    int     `json:"total_users"`
	ActiveUsers   int     `json:"active_users"`
	MRR           float64 `json:"mrr"`
	TotalRevenue  float64 `json:"total_revenue"`
	DocumentsRead int     `json:"documents_read"`
}

func (s *AdminService) GetDashboardAnalytics(ctx context.Context) (*Analytics, error) {
	// In a real implementation, you would query these from user logs, subscriptions, and documents tables
	// For now, we'll return mock data or basic counts
	var totalUsers int
	s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users").Scan(&totalUsers)

	return &Analytics{
		TotalUsers:    totalUsers,
		ActiveUsers:   totalUsers / 2, // mock
		MRR:           4500.50,        // mock
		TotalRevenue:  12500.00,       // mock
		DocumentsRead: 15420,          // mock
	}, nil
}

type UserAdmin struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Plan      string    `json:"plan"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *AdminService) ListUsers(ctx context.Context, limit, offset int) ([]UserAdmin, int, error) {
	var total int
	s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users").Scan(&total)

	rows, err := s.db.QueryContext(ctx, "SELECT id, email, COALESCE(display_name, ''), created_at FROM users ORDER BY created_at DESC LIMIT $1 OFFSET $2", limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []UserAdmin
	for rows.Next() {
		var u UserAdmin
		if err := rows.Scan(&u.ID, &u.Email, &u.Name, &u.CreatedAt); err != nil {
			return nil, 0, err
		}
		// Mock plan and status since subscriptions might not be fully fleshed out
		u.Plan = "Free"
		u.Status = "Active"
		users = append(users, u)
	}

	return users, total, nil
}

type BillingStat struct {
	Month   string  `json:"month"`
	Revenue float64 `json:"revenue"`
	MRR     float64 `json:"mrr"`
}

func (s *AdminService) GetBillingStats(ctx context.Context) ([]BillingStat, error) {
	// Mock implementation
	return []BillingStat{
		{Month: "Jan", Revenue: 2000, MRR: 2000},
		{Month: "Feb", Revenue: 2500, MRR: 2200},
		{Month: "Mar", Revenue: 3100, MRR: 2600},
		{Month: "Apr", Revenue: 4000, MRR: 3500},
	}, nil
}

type CostMetric struct {
	Month    string  `json:"month"`
	LLMCost  float64 `json:"llm_cost"`
	TTSCost  float64 `json:"tts_cost"`
	Infra    float64 `json:"infra"`
}

func (s *AdminService) GetCostMetrics(ctx context.Context) ([]CostMetric, error) {
	// Mock implementation
	return []CostMetric{
		{Month: "Jan", LLMCost: 100, TTSCost: 300, Infra: 200},
		{Month: "Feb", LLMCost: 150, TTSCost: 400, Infra: 200},
		{Month: "Mar", LLMCost: 200, TTSCost: 550, Infra: 250},
		{Month: "Apr", LLMCost: 300, TTSCost: 800, Infra: 250},
	}, nil
}
