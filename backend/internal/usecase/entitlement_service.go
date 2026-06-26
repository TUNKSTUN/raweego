package usecase

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/raweego/backend/internal/domain"
)

// PlanLimits defines resource limits per subscription plan.
type PlanLimits struct {
	Documents        int
	NarrationMinutes int
	AIRequests       int
	StorageBytes     int64
}

// planLimitTable maps plan name → limits.
var planLimitTable = map[string]PlanLimits{
	"free":            {Documents: 10, NarrationMinutes: 60, AIRequests: 20, StorageBytes: 1073741824},          // 1 GB
	"trial":           {Documents: 25, NarrationMinutes: 200, AIRequests: 50, StorageBytes: 5368709120},         // 5 GB
	"premium_monthly": {Documents: 9999, NarrationMinutes: 99999, AIRequests: 9999, StorageBytes: 107374182400}, // 100 GB
	"premium_yearly":  {Documents: 9999, NarrationMinutes: 99999, AIRequests: 9999, StorageBytes: 107374182400},
	"lifetime":        {Documents: 9999, NarrationMinutes: 99999, AIRequests: 9999, StorageBytes: 107374182400},
}

// EntitlementService is the single source of truth for all plan-limit checks.
// No route handler should check plan limits directly — always call this service.
type EntitlementService struct {
	db *sql.DB
}

func NewEntitlementService(db *sql.DB) *EntitlementService {
	return &EntitlementService{db: db}
}

// GetLimits returns the plan limits for a user.
func (s *EntitlementService) GetLimits(ctx context.Context, userID uuid.UUID) (PlanLimits, string, error) {
	var plan string
	err := s.db.QueryRowContext(ctx, `SELECT COALESCE(plan, 'free') FROM users WHERE id = $1`, userID).Scan(&plan)
	if err != nil {
		return planLimitTable["free"], "free", nil
	}
	limits, ok := planLimitTable[plan]
	if !ok {
		limits = planLimitTable["free"]
	}
	return limits, plan, nil
}

// CheckDocumentUpload verifies the user has not reached their document upload limit.
func (s *EntitlementService) CheckDocumentUpload(ctx context.Context, userID uuid.UUID) error {
	limits, _, err := s.GetLimits(ctx, userID)
	if err != nil {
		return err
	}

	var count int
	s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM documents WHERE user_id = $1`, userID).Scan(&count)
	if count >= limits.Documents {
		return domain.ErrUploadLimit
	}
	return nil
}

// CheckStorageLimit verifies the user has not exceeded their storage quota.
func (s *EntitlementService) CheckStorageLimit(ctx context.Context, userID uuid.UUID, additionalBytes int64) error {
	limits, _, err := s.GetLimits(ctx, userID)
	if err != nil {
		return err
	}

	var usedBytes int64
	s.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(file_size_bytes), 0) FROM documents WHERE user_id = $1`, userID).Scan(&usedBytes)
	if usedBytes+additionalBytes > limits.StorageBytes {
		return domain.ErrStorageLimit
	}
	return nil
}

// CheckAIRequest verifies the user hasn't exceeded their AI request quota.
func (s *EntitlementService) CheckAIRequest(ctx context.Context, userID uuid.UUID) error {
	limits, _, err := s.GetLimits(ctx, userID)
	if err != nil {
		return err
	}

	// Count requests in current calendar month
	var count int
	s.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM ai_requests
		WHERE user_id = $1
		  AND created_at >= date_trunc('month', NOW())
	`, userID).Scan(&count)

	if count >= limits.AIRequests {
		return domain.ErrAIRequestLimit
	}
	return nil
}

// LogAIRequest records an AI usage event (call after a successful AI response).
func (s *EntitlementService) LogAIRequest(ctx context.Context, userID uuid.UUID, requestType string, documentID *uuid.UUID) {
	if documentID != nil {
		s.db.ExecContext(ctx, `
			INSERT INTO ai_requests (user_id, request_type, document_id, created_at)
			VALUES ($1, $2, $3, NOW())
		`, userID, requestType, documentID)
	} else {
		s.db.ExecContext(ctx, `
			INSERT INTO ai_requests (user_id, request_type, created_at)
			VALUES ($1, $2, NOW())
		`, userID, requestType)
	}
}

// GetUsage returns current usage stats for a user.
func (s *EntitlementService) GetUsage(ctx context.Context, userID uuid.UUID) (map[string]interface{}, error) {
	limits, plan, _ := s.GetLimits(ctx, userID)

	var docsUploaded int
	var storageBytes int64
	var narrationMinutes int
	var aiRequests int

	s.db.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(file_size_bytes), 0) FROM documents WHERE user_id = $1`, userID).
		Scan(&docsUploaded, &storageBytes)

	s.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(n.duration_seconds) / 60, 0)::int
		FROM narrations n WHERE n.user_id = $1`, userID).Scan(&narrationMinutes)

	s.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM ai_requests
		WHERE user_id = $1 AND created_at >= date_trunc('month', NOW())`, userID).Scan(&aiRequests)

	return map[string]interface{}{
		"plan": plan,
		"usage": map[string]interface{}{
			"documents_uploaded":     docsUploaded,
			"storage_bytes_used":     storageBytes,
			"narration_minutes_used": narrationMinutes,
			"ai_requests_used":       aiRequests,
		},
		"limits": map[string]interface{}{
			"documents":         limits.Documents,
			"storage_bytes":     limits.StorageBytes,
			"narration_minutes": limits.NarrationMinutes,
			"ai_requests":       limits.AIRequests,
		},
	}, nil
}

// IsPremium returns true for paying subscribers.
func (s *EntitlementService) IsPremium(ctx context.Context, userID uuid.UUID) bool {
	_, plan, err := s.GetLimits(ctx, userID)
	if err != nil {
		return false
	}
	return plan == "premium_monthly" || plan == "premium_yearly" || plan == "lifetime"
}

// CheckFeatureAccess returns an error if the user's plan doesn't include a feature.
func (s *EntitlementService) CheckFeatureAccess(ctx context.Context, userID uuid.UUID, feature string) error {
	premiumFeatures := map[string]bool{
		"premium_voices":    true,
		"unlimited_uploads": true,
		"ai_study":          false, // available on free (limited)
		"ai_ask":            false,
		"offline_download":  true,
	}

	requiresPremium, known := premiumFeatures[feature]
	if !known {
		return nil // Unknown features are accessible
	}
	if !requiresPremium {
		return nil
	}
	if !s.IsPremium(ctx, userID) {
		return fmt.Errorf("%w: %s requires a premium subscription", domain.ErrEntitlementDenied, feature)
	}
	return nil
}
