package routes

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/raweego/backend/internal/api/response"
)

type SearchResult struct {
	SentenceID    string  `json:"sentence_id"`
	DocumentID    string  `json:"document_id"`
	DocumentTitle string  `json:"document_title"`
	SentenceIndex int     `json:"sentence_index"`
	Text          string  `json:"text"`
	Rank          float64 `json:"rank"`
}

func SetupSearchRoutes(router *gin.RouterGroup, db *sql.DB) {
	// GET /api/v1/search?q=<query>&doc_id=<optional>&limit=<optional>
	// @Summary Full-text search across document sentences
	// @Description Searches document sentences using PostgreSQL FTS (tsvector/GIN). Optionally scoped to a single document.
	// @Tags Search
	// @Produce json
	// @Param q query string true "Search query"
	// @Param doc_id query string false "Limit search to a specific document"
	// @Param limit query int false "Max results (default 20)"
	// @Success 200 {object} map[string]interface{}
	// @Router /search [get]
	router.GET("/search", func(c *gin.Context) {
		query := c.Query("q")
		if query == "" {
			response.Error(c, http.StatusBadRequest, "query parameter 'q' is required")
			return
		}

		userIDStr, _ := c.Get("user_id")
		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "invalid user ID")
			return
		}

		limitStr := c.DefaultQuery("limit", "20")
		limit, err := strconv.Atoi(limitStr)
		if err != nil || limit <= 0 || limit > 100 {
			limit = 20
		}

		docIDStr := c.Query("doc_id")

		var rows *sql.Rows

		if docIDStr != "" {
			docID, err := uuid.Parse(docIDStr)
			if err != nil {
				response.Error(c, http.StatusBadRequest, "invalid doc_id")
				return
			}
			// FTS scoped to single document — verify ownership
			ftsQuery := `
				SELECT ds.id, ds.document_id, d.title, ds.sentence_index, ds.text,
				       ts_rank(to_tsvector('english', ds.text), plainto_tsquery('english', $1)) AS rank
				FROM document_sentences ds
				JOIN documents d ON d.id = ds.document_id
				WHERE ds.document_id = $2
				  AND d.user_id = $3
				  AND to_tsvector('english', ds.text) @@ plainto_tsquery('english', $1)
				ORDER BY rank DESC, ds.sentence_index ASC
				LIMIT $4
			`
			rows, err = db.QueryContext(c.Request.Context(), ftsQuery, query, docID, userID, limit)
		} else {
			// Cross-document FTS (all user docs)
			ftsQuery := `
				SELECT ds.id, ds.document_id, d.title, ds.sentence_index, ds.text,
				       ts_rank(to_tsvector('english', ds.text), plainto_tsquery('english', $1)) AS rank
				FROM document_sentences ds
				JOIN documents d ON d.id = ds.document_id
				WHERE d.user_id = $2
				  AND to_tsvector('english', ds.text) @@ plainto_tsquery('english', $1)
				ORDER BY rank DESC, ds.sentence_index ASC
				LIMIT $3
			`
			rows, err = db.QueryContext(c.Request.Context(), ftsQuery, query, userID, limit)
		}

		if err != nil {
			response.Error(c, http.StatusInternalServerError, "search query failed")
			return
		}
		defer rows.Close()

		var results []SearchResult
		for rows.Next() {
			var r SearchResult
			if err := rows.Scan(&r.SentenceID, &r.DocumentID, &r.DocumentTitle, &r.SentenceIndex, &r.Text, &r.Rank); err != nil {
				continue
			}
			results = append(results, r)
		}

		if results == nil {
			results = []SearchResult{}
		}

		response.Success(c, gin.H{
			"query":   query,
			"count":   len(results),
			"results": results,
		})
	})
}
