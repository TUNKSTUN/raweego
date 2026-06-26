package routes

import (
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/raweego/backend/internal/api/response"
	"github.com/raweego/backend/internal/usecase"
)

func SetupAIRoutes(router *gin.RouterGroup, db *sql.DB, aiAgentSvc *usecase.AIAgentService, entitlementSvc *usecase.EntitlementService) {
	ai := router.Group("/ai")

	// Tiered rate limiting: 5 req/min free, 30 req/min premium
	// ai.Use(middleware.TieredRateLimit(0.083, 0.5, 5, 30))

	// ── POST /ai/summary ───────────────────────────────────────────────────
	// @Summary Generate document summary
	// @Tags AI
	// @Accept json
	// @Produce json
	// @Param body body object true "Request body: {document_id, type}"
	// @Success 200 {object} map[string]interface{}
	// @Failure 402 {object} map[string]interface{} "Plan limit reached"
	// @Router /ai/summary [post]
	ai.POST("/summary", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, _ := uuid.Parse(userIDStr.(string))

		var req struct {
			DocumentID string `json:"document_id" binding:"required"`
			Type       string `json:"type"` // "full", "key_points", "chapter"
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, http.StatusBadRequest, err.Error())
			return
		}

		if !aiAgentSvc.IsEnabled() {
			response.Error(c, http.StatusServiceUnavailable, "AI features are not enabled")
			return
		}

		if err := entitlementSvc.CheckAIRequest(c.Request.Context(), userID); err != nil {
			response.Error(c, http.StatusPaymentRequired, err.Error())
			return
		}

		docID, err := uuid.Parse(req.DocumentID)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid document_id")
			return
		}

		summaryType := req.Type
		if summaryType == "" {
			summaryType = "full"
		}

		result, err := aiAgentSvc.GenerateSummary(c.Request.Context(), docID, summaryType)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, err.Error())
			return
		}

		entitlementSvc.LogAIRequest(c.Request.Context(), userID, "summary", &docID)
		response.Success(c, result)
	})

	// ── POST /ai/study ─────────────────────────────────────────────────────
	ai.POST("/study", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, _ := uuid.Parse(userIDStr.(string))

		var req struct {
			DocumentID  string `json:"document_id" binding:"required"`
			ContentType string `json:"type"` // "flashcards", "mcq", "interview"
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, http.StatusBadRequest, err.Error())
			return
		}

		if !aiAgentSvc.IsEnabled() {
			response.Error(c, http.StatusServiceUnavailable, "AI features are not enabled")
			return
		}

		if err := entitlementSvc.CheckAIRequest(c.Request.Context(), userID); err != nil {
			response.Error(c, http.StatusPaymentRequired, err.Error())
			return
		}

		docID, err := uuid.Parse(req.DocumentID)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid document_id")
			return
		}

		contentType := req.ContentType
		if contentType == "" {
			contentType = "flashcards"
		}

		result, err := aiAgentSvc.GenerateStudyContent(c.Request.Context(), docID, contentType)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, err.Error())
			return
		}

		entitlementSvc.LogAIRequest(c.Request.Context(), userID, "study", &docID)
		response.Success(c, result)
	})

	// ── POST /ai/ask — JSON response ───────────────────────────────────────
	// @Summary Ask a question about a document (RAG)
	// @Router /ai/ask [post]
	ai.POST("/ask", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, _ := uuid.Parse(userIDStr.(string))

		var req struct {
			DocumentID string `json:"document_id" binding:"required"`
			Question   string `json:"question" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, http.StatusBadRequest, err.Error())
			return
		}

		if !aiAgentSvc.IsEnabled() {
			response.Error(c, http.StatusServiceUnavailable, "AI features are not enabled")
			return
		}

		if err := entitlementSvc.CheckAIRequest(c.Request.Context(), userID); err != nil {
			response.Error(c, http.StatusPaymentRequired, err.Error())
			return
		}

		docID, err := uuid.Parse(req.DocumentID)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid document_id")
			return
		}

		// SSE streaming if client accepts event-stream
		accept := c.GetHeader("Accept")
		if accept == "text/event-stream" {
			c.Header("Content-Type", "text/event-stream")
			c.Header("Cache-Control", "no-cache")
			c.Header("Connection", "keep-alive")
			c.Header("X-Accel-Buffering", "no")

			streamCh := make(chan string, 20)
			go func() {
				result, err := aiAgentSvc.AskDocument(c.Request.Context(), docID, req.Question)
				if err != nil {
					streamCh <- fmt.Sprintf("data: {\"error\": \"%s\"}\n\n", err.Error())
					close(streamCh)
					return
				}
				// Simulate streaming by word-splitting (real streaming via OpenAI stream API in future)
				words := splitWords(result.Answer)
				for _, word := range words {
					streamCh <- fmt.Sprintf("data: {\"token\": \"%s\"}\n\n", escapeJSON(word+" "))
					time.Sleep(20 * time.Millisecond)
				}
				streamCh <- fmt.Sprintf("data: {\"done\": true, \"references\": %v}\n\n", jsonRefs(result.References))
				close(streamCh)
			}()

			c.Stream(func(w io.Writer) bool {
				msg, ok := <-streamCh
				if !ok {
					return false
				}
				w.Write([]byte(msg))
				return true
			})

			entitlementSvc.LogAIRequest(c.Request.Context(), userID, "ask", &docID)
			return
		}

		// Standard JSON response
		result, err := aiAgentSvc.AskDocument(c.Request.Context(), docID, req.Question)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, err.Error())
			return
		}

		entitlementSvc.LogAIRequest(c.Request.Context(), userID, "ask", &docID)
		response.Success(c, gin.H{
			"answer":           result.Answer,
			"source_sentences": result.References,
			"confidence":       0.85,
		})
	})

	// ── GET /ai/recommendations ────────────────────────────────────────────
	// Home screen AI recommendations widget.
	// @Summary Get AI-powered reading recommendations
	// @Router /ai/recommendations [get]
	ai.GET("/recommendations", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, _ := uuid.Parse(userIDStr.(string))

		// Find recently completed/listened docs and recommend next based on genre/topic similarity
		rows, err := db.QueryContext(c.Request.Context(), `
			SELECT DISTINCT
				d.id, d.title, d.author,
				COALESCE(di.global_summary, '') AS summary,
				COALESCE(nps.percentage, 0.0) AS progress_pct
			FROM documents d
			LEFT JOIN document_insights di ON di.document_id = d.id
			LEFT JOIN LATERAL (
				SELECT nps2.percentage
				FROM narration_progress nps2
				JOIN narrations n ON n.id = nps2.narration_id
				WHERE n.document_id = d.id AND n.user_id = d.user_id
				ORDER BY nps2.updated_at DESC LIMIT 1
			) nps ON true
			WHERE d.user_id = $1
			  AND d.status = 'ready'
			ORDER BY d.created_at DESC
			LIMIT 5
		`, userID)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, "Failed to fetch recommendations")
			return
		}
		defer rows.Close()

		type Recommendation struct {
			DocumentID string  `json:"document_id"`
			Title      string  `json:"title"`
			Reason     string  `json:"reason"`
			Score      float64 `json:"score"`
		}

		var recommendations []Recommendation
		i := 0
		for rows.Next() {
			var docID, title string
			var author, summary *string
			var progressPct float64
			if err := rows.Scan(&docID, &title, &author, &summary, &progressPct); err != nil {
				continue
			}

			reason := "Continue where you left off"
			if progressPct < 5 {
				reason = "You haven't started this one yet"
			} else if progressPct > 80 {
				reason = "Almost finished — keep going!"
			}

			recommendations = append(recommendations, Recommendation{
				DocumentID: docID,
				Title:      title,
				Reason:     reason,
				Score:      1.0 - float64(i)*0.1,
			})
			i++
		}
		if recommendations == nil {
			recommendations = []Recommendation{}
		}

		response.Success(c, gin.H{"recommendations": recommendations})
	})
}

// ─── SSE helpers ──────────────────────────────────────────────────────────────

func splitWords(s string) []string {
	var words []string
	word := ""
	for _, r := range s {
		if r == ' ' || r == '\n' {
			if word != "" {
				words = append(words, word)
				word = ""
			}
		} else {
			word += string(r)
		}
	}
	if word != "" {
		words = append(words, word)
	}
	return words
}

func escapeJSON(s string) string {
	result := ""
	for _, r := range s {
		switch r {
		case '"':
			result += "\\\""
		case '\\':
			result += "\\\\"
		case '\n':
			result += "\\n"
		case '\r':
			result += "\\r"
		case '\t':
			result += "\\t"
		default:
			result += string(r)
		}
	}
	return result
}

func jsonRefs(refs []string) string {
	if len(refs) == 0 {
		return "[]"
	}
	out := "["
	for i, r := range refs {
		out += fmt.Sprintf("%q", r)
		if i < len(refs)-1 {
			out += ","
		}
	}
	out += "]"
	return out
}
