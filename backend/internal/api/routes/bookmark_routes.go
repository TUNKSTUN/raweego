package routes

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/raweego/backend/internal/api/response"
)

func SetupBookmarkRoutes(router *gin.RouterGroup, db *sql.DB) {
	bookmarks := router.Group("/bookmarks")

	// GET /api/v1/bookmarks?document_id=<optional>
	// @Summary List user's bookmarks
	// @Tags Bookmarks
	// @Produce json
	// @Success 200 {object} map[string]interface{}
	// @Router /bookmarks [get]
	bookmarks.GET("", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "invalid user ID")
			return
		}

		type BookmarkWithNote struct {
			ID            string    `json:"id"`
			DocumentID    string    `json:"document_id"`
			DocumentTitle string    `json:"document_title"`
			SentenceIndex int       `json:"sentence_index"`
			Preview       *string   `json:"preview"`
			NoteID        *string   `json:"note_id"`
			NoteContent   *string   `json:"note_content"`
			CreatedAt     time.Time `json:"created_at"`
		}

		docIDStr := c.Query("document_id")
		var rows *sql.Rows

		if docIDStr != "" {
			docID, err := uuid.Parse(docIDStr)
			if err != nil {
				response.Error(c, http.StatusBadRequest, "invalid document_id")
				return
			}
			rows, err = db.QueryContext(c.Request.Context(), `
				SELECT b.id, b.document_id, d.title, b.sentence_index, b.preview,
				       n.id, n.content, b.created_at
				FROM bookmarks b
				JOIN documents d ON d.id = b.document_id
				LEFT JOIN notes n ON n.bookmark_id = b.id
				WHERE b.user_id = $1 AND b.document_id = $2
				ORDER BY b.created_at DESC
			`, userID, docID)
		} else {
			rows, err = db.QueryContext(c.Request.Context(), `
				SELECT b.id, b.document_id, d.title, b.sentence_index, b.preview,
				       n.id, n.content, b.created_at
				FROM bookmarks b
				JOIN documents d ON d.id = b.document_id
				LEFT JOIN notes n ON n.bookmark_id = b.id
				WHERE b.user_id = $1
				ORDER BY b.created_at DESC
			`, userID)
		}

		if err != nil {
			response.Error(c, http.StatusInternalServerError, "failed to fetch bookmarks")
			return
		}
		defer rows.Close()

		var result []BookmarkWithNote
		for rows.Next() {
			var bm BookmarkWithNote
			if err := rows.Scan(
				&bm.ID, &bm.DocumentID, &bm.DocumentTitle, &bm.SentenceIndex,
				&bm.Preview, &bm.NoteID, &bm.NoteContent, &bm.CreatedAt,
			); err != nil {
				continue
			}
			result = append(result, bm)
		}

		if result == nil {
			result = []BookmarkWithNote{}
		}
		response.Success(c, gin.H{"bookmarks": result, "count": len(result)})
	})

	// POST /api/v1/bookmarks
	// @Summary Create a bookmark
	// @Tags Bookmarks
	// @Accept json
	// @Produce json
	// @Router /bookmarks [post]
	bookmarks.POST("", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "invalid user ID")
			return
		}

		var req struct {
			DocumentID    string  `json:"document_id" binding:"required"`
			SentenceIndex int     `json:"sentence_index"`
			Preview       *string `json:"preview"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, http.StatusBadRequest, err.Error())
			return
		}

		docID, err := uuid.Parse(req.DocumentID)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid document_id")
			return
		}

		var bookmarkID uuid.UUID
		err = db.QueryRowContext(c.Request.Context(), `
			INSERT INTO bookmarks (user_id, document_id, sentence_index, preview)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT DO NOTHING
			RETURNING id
		`, userID, docID, req.SentenceIndex, req.Preview).Scan(&bookmarkID)

		if err != nil {
			// Could be duplicate — try to fetch existing
			err = db.QueryRowContext(c.Request.Context(), `
				SELECT id FROM bookmarks WHERE user_id = $1 AND document_id = $2 AND sentence_index = $3
			`, userID, docID, req.SentenceIndex).Scan(&bookmarkID)
			if err != nil {
				response.Error(c, http.StatusInternalServerError, "failed to create bookmark")
				return
			}
		}

		response.Success(c, gin.H{"bookmark_id": bookmarkID.String(), "message": response.MsgBookmarkCreated})
	})

	// DELETE /api/v1/bookmarks/:id
	// @Summary Delete a bookmark
	// @Tags Bookmarks
	// @Router /bookmarks/{id} [delete]
	bookmarks.DELETE("/:id", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "invalid user ID")
			return
		}

		bookmarkID, err := uuid.Parse(c.Param("id"))
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid bookmark ID")
			return
		}

		res, err := db.ExecContext(c.Request.Context(), `
			DELETE FROM bookmarks WHERE id = $1 AND user_id = $2
		`, bookmarkID, userID)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, "failed to delete bookmark")
			return
		}

		n, _ := res.RowsAffected()
		if n == 0 {
			response.Error(c, http.StatusNotFound, "bookmark not found")
			return
		}

		response.Success(c, gin.H{"message": response.MsgBookmarkDeleted})
	})

	// POST /api/v1/bookmarks/:id/notes
	// @Summary Create or update a note on a bookmark
	// @Tags Bookmarks
	// @Accept json
	// @Produce json
	// @Router /bookmarks/{id}/notes [post]
	bookmarks.POST("/:id/notes", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "invalid user ID")
			return
		}

		bookmarkID, err := uuid.Parse(c.Param("id"))
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid bookmark ID")
			return
		}

		var req struct {
			Content string `json:"content" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, http.StatusBadRequest, err.Error())
			return
		}

		// Verify the bookmark belongs to this user
		var count int
		db.QueryRowContext(c.Request.Context(), `SELECT COUNT(1) FROM bookmarks WHERE id = $1 AND user_id = $2`, bookmarkID, userID).Scan(&count)
		if count == 0 {
			response.Error(c, http.StatusForbidden, "bookmark not found or access denied")
			return
		}

		var noteID uuid.UUID
		err = db.QueryRowContext(c.Request.Context(), `
			INSERT INTO notes (bookmark_id, content, updated_at)
			VALUES ($1, $2, NOW())
			ON CONFLICT (bookmark_id) DO UPDATE SET content = EXCLUDED.content, updated_at = NOW()
			RETURNING id
		`, bookmarkID, req.Content).Scan(&noteID)

		if err != nil {
			// notes table may not have unique constraint on bookmark_id — use upsert fallback
			err = db.QueryRowContext(c.Request.Context(), `
				INSERT INTO notes (bookmark_id, content)
				VALUES ($1, $2)
				RETURNING id
			`, bookmarkID, req.Content).Scan(&noteID)
			if err != nil {
				response.Error(c, http.StatusInternalServerError, "failed to save note")
				return
			}
		}

		response.Success(c, gin.H{"note_id": noteID.String(), "message": response.MsgNoteSaved})
	})

	// DELETE /api/v1/bookmarks/:id/notes
	// @Summary Delete the note on a bookmark
	// @Tags Bookmarks
	// @Router /bookmarks/{id}/notes [delete]
	bookmarks.DELETE("/:id/notes", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "invalid user ID")
			return
		}

		bookmarkID, err := uuid.Parse(c.Param("id"))
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid bookmark ID")
			return
		}

		// Verify ownership
		var count int
		db.QueryRowContext(c.Request.Context(), `SELECT COUNT(1) FROM bookmarks WHERE id = $1 AND user_id = $2`, bookmarkID, userID).Scan(&count)
		if count == 0 {
			response.Error(c, http.StatusForbidden, "bookmark not found or access denied")
			return
		}

		db.ExecContext(c.Request.Context(), `DELETE FROM notes WHERE bookmark_id = $1`, bookmarkID)
		response.Success(c, gin.H{"message": response.MsgNoteDeleted})
	})
}
