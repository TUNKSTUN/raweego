package routes

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/raweego/backend/internal/api/response"
	"github.com/raweego/backend/internal/usecase"
)

func SetupUserRoutes(r *gin.RouterGroup, db *sql.DB, userSvc *usecase.UserService) {
	users := r.Group("/users")

	// ── GET /users/wallet ──────────────────────────────────────────────────
	users.GET("/wallet", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "Unauthorized")
			return
		}
		wallet, err := userSvc.GetWallet(c.Request.Context(), userID)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, err.Error())
			return
		}
		c.JSON(http.StatusOK, wallet)
	})

	// ── GET /users/statistics ──────────────────────────────────────────────
	users.GET("/statistics", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "Unauthorized")
			return
		}

		var docsRead, sentencesRead int
		var narrationMinutes int
		var currentStreak, longestStreak int
		var lastActiveAt *time.Time

		db.QueryRowContext(c.Request.Context(), `
			SELECT
				COUNT(DISTINCT n.document_id)::int,
				COALESCE(SUM(n.duration_seconds) / 60, 0)::int,
				COALESCE((
					SELECT SUM(nps.sentence_index)
					FROM narration_progress nps
					JOIN narrations nr ON nr.id = nps.narration_id
					WHERE nr.user_id = $1
				), 0)::int,
				MAX(nps.updated_at)
			FROM narrations n
			LEFT JOIN narration_progress nps ON nps.narration_id = n.id
			WHERE n.user_id = $1
		`, userID).Scan(&docsRead, &narrationMinutes, &sentencesRead, &lastActiveAt)

		// Streak: count consecutive days with activity in narration_progress
		db.QueryRowContext(c.Request.Context(), `
			WITH daily AS (
				SELECT DISTINCT DATE(nps.updated_at) AS activity_date
				FROM narration_progress nps
				JOIN narrations n ON n.id = nps.narration_id
				WHERE n.user_id = $1
			),
			streak AS (
				SELECT activity_date,
				       ROW_NUMBER() OVER (ORDER BY activity_date DESC) AS rn,
				       activity_date - (ROW_NUMBER() OVER (ORDER BY activity_date DESC) * INTERVAL '1 day')::interval AS grp
				FROM daily
			)
			SELECT COUNT(*)::int FROM streak WHERE grp = (
				SELECT grp FROM streak WHERE activity_date = CURRENT_DATE LIMIT 1
			)
		`, userID).Scan(&currentStreak)

		db.QueryRowContext(c.Request.Context(), `
			WITH daily AS (
				SELECT DISTINCT DATE(nps.updated_at) AS activity_date
				FROM narration_progress nps
				JOIN narrations n ON n.id = nps.narration_id
				WHERE n.user_id = $1
			),
			groups AS (
				SELECT activity_date,
				       activity_date - (ROW_NUMBER() OVER (ORDER BY activity_date) * INTERVAL '1 day')::interval AS grp
				FROM daily
			)
			SELECT MAX(cnt)::int FROM (
				SELECT COUNT(*)::int AS cnt FROM groups GROUP BY grp
			) sub
		`, userID).Scan(&longestStreak)

		response.Success(c, gin.H{
			"documents_read":      docsRead,
			"narration_minutes":   narrationMinutes,
			"sentences_read":      sentencesRead,
			"current_streak_days": currentStreak,
			"longest_streak_days": longestStreak,
			"last_active_at":      lastActiveAt,
		})
	})

	// ── GET /users/settings ────────────────────────────────────────────────
	users.GET("/settings", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "Unauthorized")
			return
		}

		settings, err := userSvc.GetSettings(c.Request.Context(), userID)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, err.Error())
			return
		}

		var theme string
		var notificationsEnabled, downloadOnWifiOnly bool
		db.QueryRowContext(c.Request.Context(), `
			SELECT COALESCE(theme, 'dark'), COALESCE(notifications_enabled, true), COALESCE(download_on_wifi_only, true)
			FROM user_app_settings WHERE user_id = $1
		`, userID).Scan(&theme, &notificationsEnabled, &downloadOnWifiOnly)

		response.Success(c, gin.H{
			"playback": gin.H{
				"speech_rate":      settings.SpeechRate,
				"sentence_gap_ms":  settings.SentenceGap,
				"paragraph_gap_ms": settings.ParagraphGap,
				"auto_advance":     true,
			},
			"app": gin.H{
				"theme":                 theme,
				"notifications_enabled": notificationsEnabled,
				"download_on_wifi_only": downloadOnWifiOnly,
			},
		})
	})

	// ── PATCH /users/settings ──────────────────────────────────────────────
	users.PATCH("/settings", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "Unauthorized")
			return
		}

		var req struct {
			Playback *struct {
				SpeechRate     *float64 `json:"speech_rate"`
				SentenceGapMs  *int     `json:"sentence_gap_ms"`
				ParagraphGapMs *int     `json:"paragraph_gap_ms"`
			} `json:"playback"`
			App *struct {
				Theme                *string `json:"theme"`
				NotificationsEnabled *bool   `json:"notifications_enabled"`
				DownloadOnWifiOnly   *bool   `json:"download_on_wifi_only"`
			} `json:"app"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, http.StatusBadRequest, err.Error())
			return
		}

		if req.Playback != nil {
			db.ExecContext(c.Request.Context(), `
				INSERT INTO settings (user_id, speech_rate, sentence_gap, paragraph_gap, updated_at)
				VALUES ($1, COALESCE($2, 1.0), COALESCE($3, 300), COALESCE($4, 700), NOW())
				ON CONFLICT (user_id) DO UPDATE SET
					speech_rate    = COALESCE(EXCLUDED.speech_rate, settings.speech_rate),
					sentence_gap   = COALESCE(EXCLUDED.sentence_gap, settings.sentence_gap),
					paragraph_gap  = COALESCE(EXCLUDED.paragraph_gap, settings.paragraph_gap),
					updated_at     = NOW()
			`, userID, req.Playback.SpeechRate, req.Playback.SentenceGapMs, req.Playback.ParagraphGapMs)
		}

		if req.App != nil {
			db.ExecContext(c.Request.Context(), `
				INSERT INTO user_app_settings (user_id, theme, notifications_enabled, download_on_wifi_only, updated_at)
				VALUES ($1, COALESCE($2,'dark'), COALESCE($3,true), COALESCE($4,true), NOW())
				ON CONFLICT (user_id) DO UPDATE SET
					theme                  = COALESCE(EXCLUDED.theme, user_app_settings.theme),
					notifications_enabled  = COALESCE(EXCLUDED.notifications_enabled, user_app_settings.notifications_enabled),
					download_on_wifi_only  = COALESCE(EXCLUDED.download_on_wifi_only, user_app_settings.download_on_wifi_only),
					updated_at             = NOW()
			`, userID, req.App.Theme, req.App.NotificationsEnabled, req.App.DownloadOnWifiOnly)
		}

		response.Success(c, gin.H{"status": "updated"})
	})

	// ── GET/PUT /users/settings/tts ────────────────────────────────────────
	users.GET("/settings/tts", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, _ := uuid.Parse(userIDStr.(string))
		settings, err := userSvc.GetSettings(c.Request.Context(), userID)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, err.Error())
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"use_premium_narrator": settings.UsePremiumNarrator,
			"has_api_key":          len(settings.ElevenLabsAPIKeyEncrypted) > 0,
		})
	})

	users.PUT("/settings/tts", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, _ := uuid.Parse(userIDStr.(string))

		var req struct {
			UsePremiumNarrator bool    `json:"use_premium_narrator"`
			APIKey             *string `json:"api_key"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, http.StatusBadRequest, err.Error())
			return
		}

		if err := userSvc.UpdateTTSSettings(c.Request.Context(), userID, req.UsePremiumNarrator, req.APIKey); err != nil {
			response.Error(c, http.StatusInternalServerError, err.Error())
			return
		}
		response.Success(c, gin.H{"status": "updated"})
	})

	// ── POST /users/push-token ─────────────────────────────────────────────
	users.POST("/push-token", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "Unauthorized")
			return
		}

		var req struct {
			Token    string `json:"token"    binding:"required"`
			Platform string `json:"platform" binding:"required,oneof=android ios"`
			DeviceID string `json:"device_id" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, http.StatusBadRequest, err.Error())
			return
		}

		_, err = db.ExecContext(c.Request.Context(), `
			INSERT INTO push_tokens (user_id, token, platform, device_id, created_at, last_seen)
			VALUES ($1, $2, $3, $4, NOW(), NOW())
			ON CONFLICT (device_id) DO UPDATE SET
				token     = EXCLUDED.token,
				last_seen = NOW()
		`, userID, req.Token, req.Platform, req.DeviceID)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, "Failed to register push token")
			return
		}

		response.Success(c, gin.H{"status": "registered"})
	})

	// ── DELETE /users/push-token ───────────────────────────────────────────
	users.DELETE("/push-token", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "Unauthorized")
			return
		}

		deviceID := c.Query("device_id")
		if deviceID == "" {
			// Remove all tokens for this user (logout)
			db.ExecContext(c.Request.Context(), `DELETE FROM push_tokens WHERE user_id = $1`, userID)
		} else {
			db.ExecContext(c.Request.Context(), `DELETE FROM push_tokens WHERE user_id = $1 AND device_id = $2`, userID, deviceID)
		}

		response.Success(c, gin.H{"status": "deregistered"})
	})

	// ── GET /users/notification-preferences ───────────────────────────────
	users.GET("/notification-preferences", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, _ := uuid.Parse(userIDStr.(string))

		var documentReady, narrationReady, trialReminders, streakReminders, weeklyDigest, marketing bool
		err := db.QueryRowContext(c.Request.Context(), `
			SELECT document_ready, narration_ready, trial_reminders, streak_reminders, weekly_digest, marketing
			FROM notification_preferences WHERE user_id = $1
		`, userID).Scan(&documentReady, &narrationReady, &trialReminders, &streakReminders, &weeklyDigest, &marketing)

		if err == sql.ErrNoRows {
			// Return defaults
			response.Success(c, gin.H{
				"document_ready":   true,
				"narration_ready":  true,
				"trial_reminders":  true,
				"streak_reminders": true,
				"weekly_digest":    true,
				"marketing":        false,
			})
			return
		} else if err != nil {
			response.Error(c, http.StatusInternalServerError, err.Error())
			return
		}

		response.Success(c, gin.H{
			"document_ready":   documentReady,
			"narration_ready":  narrationReady,
			"trial_reminders":  trialReminders,
			"streak_reminders": streakReminders,
			"weekly_digest":    weeklyDigest,
			"marketing":        marketing,
		})
	})

	// ── PATCH /users/notification-preferences ─────────────────────────────
	users.PATCH("/notification-preferences", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, _ := uuid.Parse(userIDStr.(string))

		var req struct {
			DocumentReady   *bool `json:"document_ready"`
			NarrationReady  *bool `json:"narration_ready"`
			TrialReminders  *bool `json:"trial_reminders"`
			StreakReminders *bool `json:"streak_reminders"`
			WeeklyDigest    *bool `json:"weekly_digest"`
			Marketing       *bool `json:"marketing"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, http.StatusBadRequest, err.Error())
			return
		}

		_, err := db.ExecContext(c.Request.Context(), `
			INSERT INTO notification_preferences
				(user_id, document_ready, narration_ready, trial_reminders, streak_reminders, weekly_digest, marketing, updated_at)
			VALUES ($1,
				COALESCE($2, true),  COALESCE($3, true),  COALESCE($4, true),
				COALESCE($5, true),  COALESCE($6, true),  COALESCE($7, false), NOW())
			ON CONFLICT (user_id) DO UPDATE SET
				document_ready   = COALESCE(EXCLUDED.document_ready,   notification_preferences.document_ready),
				narration_ready  = COALESCE(EXCLUDED.narration_ready,  notification_preferences.narration_ready),
				trial_reminders  = COALESCE(EXCLUDED.trial_reminders,  notification_preferences.trial_reminders),
				streak_reminders = COALESCE(EXCLUDED.streak_reminders, notification_preferences.streak_reminders),
				weekly_digest    = COALESCE(EXCLUDED.weekly_digest,     notification_preferences.weekly_digest),
				marketing        = COALESCE(EXCLUDED.marketing,         notification_preferences.marketing),
				updated_at       = NOW()
		`, userID, req.DocumentReady, req.NarrationReady, req.TrialReminders,
			req.StreakReminders, req.WeeklyDigest, req.Marketing)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, err.Error())
			return
		}

		response.Success(c, gin.H{"status": "updated"})
	})

	// ── POST /users/consent ────────────────────────────────────────────────
	users.POST("/consent", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, _ := uuid.Parse(userIDStr.(string))

		var req struct {
			Version    string `json:"version"    binding:"required"`
			AcceptedAt string `json:"accepted_at" binding:"required"`
			Analytics  bool   `json:"analytics"`
			Marketing  bool   `json:"marketing"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, http.StatusBadRequest, err.Error())
			return
		}

		db.ExecContext(c.Request.Context(), `
			UPDATE users SET
				consent_accepted_at = $2,
				consent_version     = $3,
				analytics_opt_in    = $4,
				marketing_opt_in    = $5
			WHERE id = $1
		`, userID, req.AcceptedAt, req.Version, req.Analytics, req.Marketing)

		response.Success(c, gin.H{"status": "consent recorded"})
	})
}
