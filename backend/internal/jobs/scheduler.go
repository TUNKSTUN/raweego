package jobs

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/raweego/backend/internal/logger"
	"github.com/raweego/backend/internal/usecase"
)

// Scheduler runs periodic background jobs for notifications.
type Scheduler struct {
	db       *sql.DB
	notifSvc *usecase.NotificationService
	stopCh   chan struct{}
}

// NewScheduler creates and returns a job scheduler.
func NewScheduler(db *sql.DB) *Scheduler {
	return &Scheduler{
		db:       db,
		notifSvc: usecase.NewNotificationService(db),
		stopCh:   make(chan struct{}),
	}
}

// Start launches all background cron loops. Call in a goroutine.
func (s *Scheduler) Start() {
	log.Println("[Scheduler] Starting background jobs")

	go s.runEvery(24*time.Hour, "TrialExpiryCheck", s.checkTrialExpiry)
	go s.runEvery(24*time.Hour, "StreakReminders", s.sendStreakReminders)
	go s.runEvery(7*24*time.Hour, "WeeklyDigest", s.sendWeeklyDigests)
}

// Stop signals all job loops to exit.
func (s *Scheduler) Stop() {
	close(s.stopCh)
}

// runEvery executes fn on the given interval, respecting Stop().
func (s *Scheduler) runEvery(interval time.Duration, name string, fn func(ctx context.Context)) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Run once immediately at startup
	log.Printf("[Scheduler] Running %s immediately on startup", name)
	fn(context.Background())

	for {
		select {
		case <-ticker.C:
			log.Printf("[Scheduler] Running %s", name)
			fn(context.Background())
		case <-s.stopCh:
			log.Printf("[Scheduler] Stopping %s", name)
			return
		}
	}
}

// ── Trial Expiry Check ─────────────────────────────────────────────────────

func (s *Scheduler) checkTrialExpiry(ctx context.Context) {
	// Find users whose trial ends in 3 days, 1 day, or today
	checkDays := []int{3, 1, 0}

	for _, days := range checkDays {
		targetDate := time.Now().AddDate(0, 0, days)
		rows, err := s.db.QueryContext(ctx, `
			SELECT id FROM users
			WHERE plan = 'trial'
			  AND trial_ends_at::date = $1::date
		`, targetDate.Format("2006-01-02"))
		if err != nil {
			logger.CaptureError(ctx, "Trial check query error", err, "days", days)
			continue
		}

		for rows.Next() {
			var userID uuid.UUID
			if err := rows.Scan(&userID); err != nil {
				continue
			}
			if err := s.notifSvc.NotifyTrialExpiry(ctx, userID, days); err != nil {
				logger.CaptureError(ctx, "Trial notification failed", err, "user_id", userID.String(), "days", days)
			}
		}
		rows.Close()
	}
}

// ── Streak Reminders ───────────────────────────────────────────────────────

func (s *Scheduler) sendStreakReminders(ctx context.Context) {
	// Find users who have NOT had any listening activity today
	// but have had activity in the last 7 days (active streak to protect)
	rows, err := s.db.QueryContext(ctx, `
		WITH active_users AS (
			SELECT DISTINCT nps.user_id
			FROM narration_progress nps
			JOIN narrations n ON n.id = nps.narration_id
			WHERE nps.updated_at >= NOW() - INTERVAL '7 days'
		),
		listened_today AS (
			SELECT DISTINCT nps.user_id
			FROM narration_progress nps
			JOIN narrations n ON n.id = nps.narration_id
			WHERE DATE(nps.updated_at) = CURRENT_DATE
		),
		streak_counts AS (
			SELECT nps.user_id,
			       COUNT(DISTINCT DATE(nps.updated_at)) AS streak_days
			FROM narration_progress nps
			JOIN narrations n ON n.id = nps.narration_id
			WHERE nps.updated_at >= NOW() - INTERVAL '30 days'
			GROUP BY nps.user_id
		)
		SELECT au.user_id, COALESCE(sc.streak_days, 1)
		FROM active_users au
		LEFT JOIN listened_today lt ON lt.user_id = au.user_id
		LEFT JOIN streak_counts sc ON sc.user_id = au.user_id
		WHERE lt.user_id IS NULL  -- hasn't listened today
		  AND COALESCE(sc.streak_days, 0) >= 2  -- has a streak worth protecting
	`)
	if err != nil {
		logger.CaptureError(ctx, "Streak reminder query error", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var userID uuid.UUID
		var streakDays int
		if err := rows.Scan(&userID, &streakDays); err != nil {
			continue
		}
		if err := s.notifSvc.NotifyStreakReminder(ctx, userID, streakDays); err != nil {
			logger.CaptureError(ctx, "Streak notification failed", err, "user_id", userID.String())
		}
	}
}

// ── Weekly Digest ──────────────────────────────────────────────────────────

func (s *Scheduler) sendWeeklyDigests(ctx context.Context) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT
			d.user_id,
			COUNT(DISTINCT n.document_id)::int AS docs_finished,
			COALESCE(SUM(nps_agg.listen_minutes), 0)::int AS total_minutes
		FROM narrations n
		JOIN documents d ON d.id = n.document_id
		JOIN (
			SELECT narration_id, 
			       SUM(current_sentence_index) / 60 AS listen_minutes
			FROM narration_progress
			WHERE updated_at >= NOW() - INTERVAL '7 days'
			GROUP BY narration_id
		) nps_agg ON nps_agg.narration_id = n.id
		GROUP BY d.user_id
		HAVING COUNT(DISTINCT n.document_id) > 0
	`)
	if err != nil {
		logger.CaptureError(ctx, "Weekly digest query error", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var userID uuid.UUID
		var docsFinished, totalMinutes int
		if err := rows.Scan(&userID, &docsFinished, &totalMinutes); err != nil {
			continue
		}

		hours := totalMinutes / 60
		mins := totalMinutes % 60
		durationStr := fmt.Sprintf("%dh %dm", hours, mins)
		if hours == 0 {
			durationStr = fmt.Sprintf("%dm", mins)
		}

		body := fmt.Sprintf("You listened for %s and engaged with %d document(s) this week.", durationStr, docsFinished)

		err := s.notifSvc.SendToUser(ctx, userID, "weekly_digest",
			"📊 Your week in RaweeGo", body,
			map[string]interface{}{
				"category":      "weekly_digest",
				"docs_finished": docsFinished,
				"total_minutes": totalMinutes,
				"action":        "open_profile",
			})
		if err != nil {
			logger.CaptureError(ctx, "Weekly digest failed", err, "user_id", userID.String())
		}
	}
}
