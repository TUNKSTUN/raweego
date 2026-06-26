package usecase

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sync"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

// NotificationService manages push notifications via active WebSocket connections
// and persists logs for offline clients.
type NotificationService struct {
	db          *sql.DB
	activeConns map[uuid.UUID]map[*websocket.Conn]bool
	mu          sync.RWMutex
}

func NewNotificationService(db *sql.DB) *NotificationService {
	return &NotificationService{
		db:          db,
		activeConns: make(map[uuid.UUID]map[*websocket.Conn]bool),
	}
}

// AddConnection registers a new WebSocket connection for a user.
func (s *NotificationService) AddConnection(userID uuid.UUID, conn *websocket.Conn) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.activeConns[userID] == nil {
		s.activeConns[userID] = make(map[*websocket.Conn]bool)
	}
	s.activeConns[userID][conn] = true
}

// RemoveConnection deregisters a WebSocket connection.
func (s *NotificationService) RemoveConnection(userID uuid.UUID, conn *websocket.Conn) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.activeConns[userID] != nil {
		delete(s.activeConns[userID], conn)
		if len(s.activeConns[userID]) == 0 {
			delete(s.activeConns, userID)
		}
	}
}

// NotificationPayload defines a notification to send to a user.
type NotificationPayload struct {
	UserID   uuid.UUID
	Category string
	Title    string
	Body     string
	Data     map[string]interface{}
	Sound    string // "default" or ""
	Badge    int
}

// Send delivers a notification to all active WebSockets for the user,
// respecting per-category preferences.
func (s *NotificationService) Send(ctx context.Context, p NotificationPayload) error {
	if !s.isCategoryEnabled(ctx, p.UserID, p.Category) {
		return nil
	}

	payloadBytes, err := json.Marshal(p)
	if err != nil {
		return err
	}

	s.mu.RLock()
	conns, userIsOnline := s.activeConns[p.UserID]
	
	var lastErr error
	if userIsOnline {
		for conn := range conns {
			err := conn.WriteMessage(websocket.TextMessage, payloadBytes)
			if err != nil {
				lastErr = err
				conn.Close()
				// We don't remove it here to avoid mutating map during iteration.
				// Next ping/read loop will remove it.
			}
		}
	}
	s.mu.RUnlock()

	// 4. Log notification for offline retrieval via WorkManager
	data, _ := json.Marshal(p.Data)
	s.db.ExecContext(ctx, `
		INSERT INTO notification_log (user_id, category, title, body, data, status, sent_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW())
	`, p.UserID, p.Category, p.Title, p.Body, string(data),
		map[bool]string{true: "failed", false: "sent"}[lastErr != nil])

	return lastErr
}

// SendToUser is a convenience wrapper.
func (s *NotificationService) SendToUser(ctx context.Context, userID uuid.UUID, category, title, body string, data map[string]interface{}) error {
	return s.Send(ctx, NotificationPayload{
		UserID:   userID,
		Category: category,
		Title:    title,
		Body:     body,
		Data:     data,
		Sound:    "default",
	})
}

// isCategoryEnabled checks the user's notification_preferences table.
func (s *NotificationService) isCategoryEnabled(ctx context.Context, userID uuid.UUID, category string) bool {
	colMap := map[string]string{
		"document_ready":  "document_ready",
		"narration_ready": "narration_ready",
		"trial_reminder":  "trial_reminders",
		"trial_expiry":    "trial_reminders",
		"streak_reminder": "streak_reminders",
		"weekly_digest":   "weekly_digest",
		"payment_success": "narration_ready", // always send payment confirmations
		"payment_failed":  "narration_ready",
		"marketing":       "marketing",
	}

	col, ok := colMap[category]
	if !ok {
		return true // Unknown category — send by default
	}

	// Dynamic column query — safe since col comes from hardcoded map above
	var enabled bool
	err := s.db.QueryRowContext(ctx,
		fmt.Sprintf(`SELECT COALESCE(%s, true) FROM notification_preferences WHERE user_id = $1`, col),
		userID,
	).Scan(&enabled)

	if err == sql.ErrNoRows {
		return true // No prefs row = all enabled by default
	}
	return err == nil && enabled
}

// ─── Typed Notification Helpers ───────────────────────────────────────────────

func (s *NotificationService) NotifyDocumentReady(ctx context.Context, userID uuid.UUID, documentID, documentTitle string) error {
	return s.SendToUser(ctx, userID, "document_ready",
		"📄 Your document is ready",
		fmt.Sprintf(`"%s" is ready to listen.`, documentTitle),
		map[string]interface{}{
			"category":    "document_ready",
			"document_id": documentID,
			"action":      "open_document",
		})
}

func (s *NotificationService) NotifyNarrationReady(ctx context.Context, userID uuid.UUID, documentID, narrationID, documentTitle string) error {
	return s.SendToUser(ctx, userID, "narration_ready",
		"🎧 Audio ready — start listening",
		fmt.Sprintf(`Your narration for "%s" is ready.`, documentTitle),
		map[string]interface{}{
			"category":     "narration_ready",
			"document_id":  documentID,
			"narration_id": narrationID,
			"action":       "open_player",
		})
}

func (s *NotificationService) NotifyTrialExpiry(ctx context.Context, userID uuid.UUID, daysLeft int) error {
	title := fmt.Sprintf("⏰ %d days left in your free trial", daysLeft)
	body := "Keep unlimited listening — upgrade before your trial ends."
	if daysLeft == 0 {
		title = "⚠️ Your trial ends today"
		body = "Upgrade now to keep all your progress and premium voices."
	}
	return s.SendToUser(ctx, userID, "trial_reminder", title, body,
		map[string]interface{}{
			"category":  "trial_reminder",
			"days_left": daysLeft,
			"action":    "open_plans",
		})
}

func (s *NotificationService) NotifyStreakReminder(ctx context.Context, userID uuid.UUID, streakDays int) error {
	return s.SendToUser(ctx, userID, "streak_reminder",
		"🔥 Keep your streak alive",
		fmt.Sprintf("You're on a %d-day listening streak. Don't break it today!", streakDays),
		map[string]interface{}{
			"category":    "streak_reminder",
			"streak_days": streakDays,
			"action":      "open_home",
		})
}

func (s *NotificationService) NotifyPaymentSuccess(ctx context.Context, userID uuid.UUID, plan string) error {
	return s.SendToUser(ctx, userID, "payment_success",
		"✅ Welcome to Premium!",
		"Your subscription is now active. Enjoy unlimited listening.",
		map[string]interface{}{
			"category": "payment_success",
			"plan":     plan,
		})
}

func (s *NotificationService) NotifyPaymentFailed(ctx context.Context, userID uuid.UUID) error {
	return s.SendToUser(ctx, userID, "payment_failed",
		"⚠️ Payment issue",
		"We couldn't process your payment. Update your billing details.",
		map[string]interface{}{
			"category": "payment_failed",
			"action":   "open_subscription",
		})
}

// min helper for Go < 1.21
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
