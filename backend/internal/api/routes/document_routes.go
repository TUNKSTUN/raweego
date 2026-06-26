package routes

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/raweego/backend/internal/api/middleware"
	"github.com/raweego/backend/internal/api/response"
	"github.com/raweego/backend/internal/infrastructure/storage"
	"github.com/raweego/backend/internal/usecase"
)

func SetupDocumentRoutes(router *gin.RouterGroup, db *sql.DB, processor *usecase.DocumentProcessor, storageProv storage.StorageProvider, aiAgentSvc *usecase.AIAgentService) {
	documents := router.Group("/documents").Use(middleware.SupabaseAuth())

	// ── GET /documents/:id ──────────────────────────────────────────────────
	// Expanded: includes author, type, sentence_count, word_count, progress, narration ref
	documents.GET("/:id", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			response.Error(c, http.StatusUnauthorized, response.ErrInvalidUserID)
			return
		}

		idStr := c.Param("id")
		docID, err := uuid.Parse(idStr)
		if err != nil {
			response.Error(c, http.StatusBadRequest, response.ErrInvalidDocumentID)
			return
		}

		type DocRow struct {
			ID              uuid.UUID `json:"id"`
			Title           string    `json:"title"`
			Author          *string   `json:"author"`
			FileType        *string   `json:"type"`
			Status          string    `json:"status"`
			ProcessingState string    `json:"processing_state"`
			TotalPages      int       `json:"total_pages"`
			SentenceCount   int       `json:"sentence_count"`
			WordCount       int       `json:"word_count"`
			ChapterCount    int       `json:"chapter_count"`
			CreatedAt       time.Time `json:"created_at"`
			Toc             *string   `json:"toc"`
		}

		var doc DocRow
		err = db.QueryRowContext(c.Request.Context(), `
			SELECT d.id, d.title, d.author, d.file_type,
			       d.status, d.processing_state, COALESCE(d.total_pages, 0)::int,
			       COALESCE((SELECT COUNT(*) FROM document_sentences WHERE document_id = d.id), 0)::int,
			       COALESCE(d.word_count, 0)::int,
			       COALESCE((SELECT COUNT(DISTINCT chapter_index) FROM document_sentences WHERE document_id = d.id), 0)::int,
			       d.created_at, d.toc::text
			FROM documents d
			WHERE d.id = $1 AND d.user_id = $2
		`, docID, userID).Scan(
			&doc.ID, &doc.Title, &doc.Author, &doc.FileType,
			&doc.Status, &doc.ProcessingState, &doc.TotalPages,
			&doc.SentenceCount, &doc.WordCount, &doc.ChapterCount,
			&doc.CreatedAt, &doc.Toc,
		)
		if err != nil {
			if err == sql.ErrNoRows {
				response.Error(c, http.StatusNotFound, response.ErrDocumentNotFound)
			} else {
				response.Error(c, http.StatusInternalServerError, err.Error())
			}
			return
		}

		// Progress
		var progress *gin.H
		var sentIdx int
		var pct float64
		var lastAt *time.Time
		err = db.QueryRowContext(c.Request.Context(), `
			SELECT current_sentence_index, 0.0 as percentage,
			       updated_at as last_listened_at
			FROM narration_progress nps
			JOIN narrations n ON n.id = nps.narration_id
			WHERE n.document_id = $1 AND nps.user_id = $2
			ORDER BY nps.updated_at DESC LIMIT 1
		`, docID, userID).Scan(&sentIdx, &pct, &lastAt)
		if err == nil {
			progress = &gin.H{
				"sentence_index":   sentIdx,
				"percentage":       pct,
				"last_listened_at": lastAt,
			}
		}

		// Insights
		var insGlobalSummary, insResearchBrief, insChapterSummaries *string
		db.QueryRowContext(c.Request.Context(),
			`SELECT global_summary, research_brief::text, chapter_summaries::text
			 FROM document_insights WHERE document_id = $1`, docID,
		).Scan(&insGlobalSummary, &insResearchBrief, &insChapterSummaries)

		// Narration ref
		var narrationID *string
		var narrationStatus, voiceName *string
		db.QueryRowContext(c.Request.Context(), `
			SELECT n.id::text, n.status, vp.name
			FROM narrations n
			LEFT JOIN voice_packs vp ON vp.id = n.voice_pack_id
			WHERE n.document_id = $1
			ORDER BY n.created_at DESC LIMIT 1
		`, docID, userID).Scan(&narrationID, &narrationStatus, &voiceName)

		response.Success(c, gin.H{
			"id":               doc.ID,
			"title":            doc.Title,
			"author":           doc.Author,
			"type":             doc.FileType,
			"status":           doc.Status,
			"processing_state": doc.ProcessingState,
			"total_pages":      doc.TotalPages,
			"sentence_count":   doc.SentenceCount,
			"word_count":       doc.WordCount,
			"chapter_count":    doc.ChapterCount,
			"created_at":       doc.CreatedAt,
			"toc":              doc.Toc,
			"progress":         progress,
			"insights": gin.H{
				"global_summary":    insGlobalSummary,
				"research_brief":    insResearchBrief,
				"chapter_summaries": insChapterSummaries,
			},
			"narration": gin.H{
				"id":         narrationID,
				"status":     narrationStatus,
				"voice_name": voiceName,
			},
		})
	})

	// ── PATCH /documents/:id — Rename ──────────────────────────────────────
	documents.PATCH("/:id", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, _ := uuid.Parse(userIDStr.(string))
		docID, err := uuid.Parse(c.Param("id"))
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid document ID")
			return
		}

		var req struct {
			Title string `json:"title" binding:"required,min=1,max=500"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, http.StatusBadRequest, err.Error())
			return
		}

		res, err := db.ExecContext(c.Request.Context(),
			`UPDATE documents SET title = $1 WHERE id = $2 AND user_id = $3`,
			req.Title, docID, userID,
		)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, err.Error())
			return
		}
		if rows, _ := res.RowsAffected(); rows == 0 {
			response.Error(c, http.StatusNotFound, "document not found")
			return
		}
		response.Success(c, gin.H{"id": docID, "title": req.Title})
	})

	// ── DELETE /documents/:id ───────────────────────────────────────────────
	documents.DELETE("/:id", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, _ := uuid.Parse(userIDStr.(string))
		docID, err := uuid.Parse(c.Param("id"))
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid document ID")
			return
		}

		// Fetch storage_path to clean up file
		var storagePath string
		db.QueryRowContext(c.Request.Context(),
			`SELECT COALESCE(storage_path,'') FROM documents WHERE id=$1 AND user_id=$2`,
			docID, userID,
		).Scan(&storagePath)

		res, err := db.ExecContext(c.Request.Context(),
			`DELETE FROM documents WHERE id = $1 AND user_id = $2`,
			docID, userID,
		)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, err.Error())
			return
		}
		if rows, _ := res.RowsAffected(); rows == 0 {
			response.Error(c, http.StatusNotFound, "document not found")
			return
		}

		// Delete from storage asynchronously (non-blocking)
		if storagePath != "" {
			go func() { _ = storageProv.Delete(context.Background(), storagePath) }()
		}

		response.Success(c, gin.H{"message": response.MsgDocumentDeleted})
	})

	// ── GET /documents/:id/structure ───────────────────────────────────────
	documents.GET("/:id/structure", func(c *gin.Context) {
		idStr := c.Param("id")
		docID, err := uuid.Parse(idStr)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid document ID")
			return
		}

		chapters, err := processor.ParsePDFStructure(c.Request.Context(), docID, "")
		if err != nil {
			response.Error(c, http.StatusInternalServerError, err.Error())
			return
		}

		response.Success(c, gin.H{
			"document_id": docID.String(),
			"chapters":    chapters,
		})
	})

	// ── GET /documents/:id/read — Real sentence from DB ────────────────────
	documents.GET("/:id/read", func(c *gin.Context) {
		idStr := c.Param("id")
		docID, err := uuid.Parse(idStr)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid document ID")
			return
		}
		lineIdx, _ := strconv.Atoi(c.DefaultQuery("line", "0"))

		var text string
		err = db.QueryRowContext(c.Request.Context(),
			`SELECT text FROM document_sentences
			 WHERE document_id = $1 AND sentence_index = $2`,
			docID, lineIdx,
		).Scan(&text)
		if err != nil {
			if err == sql.ErrNoRows {
				response.Error(c, http.StatusNotFound, response.ErrSentenceNotFound)
			} else {
				response.Error(c, http.StatusInternalServerError, err.Error())
			}
			return
		}

		response.Success(c, gin.H{
			"document_id":  docID.String(),
			"line_index":   lineIdx,
			"text":         text,
			"requires_tts": true,
		})
	})

	// ── GET /documents/:id/sentences — Fetch all sentences ────────────────
	documents.GET("/:id/sentences", func(c *gin.Context) {
		idStr := c.Param("id")
		docID, err := uuid.Parse(idStr)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid document ID")
			return
		}

		rows, err := db.QueryContext(c.Request.Context(),
			`SELECT sentence_index, chapter_index, text 
			 FROM document_sentences
			 WHERE document_id = $1
			 ORDER BY sentence_index ASC`,
			docID,
		)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()

		type SentenceRow struct {
			Index        int    `json:"index"`
			ChapterIndex int    `json:"chapter_index"`
			Text         string `json:"text"`
		}

		var sentences []SentenceRow
		for rows.Next() {
			var s SentenceRow
			if err := rows.Scan(&s.Index, &s.ChapterIndex, &s.Text); err != nil {
				continue
			}
			sentences = append(sentences, s)
		}

		response.Success(c, gin.H{
			"document_id": docID.String(),
			"sentences":   sentences,
		})
	})

	// ── POST /documents/:id/explain ─────────────────────────────────────────
	documents.POST("/:id/explain", func(c *gin.Context) {
		var req struct {
			Text string `json:"text" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, http.StatusBadRequest, err.Error())
			return
		}

		explanation, err := aiAgentSvc.ExplainText(c.Request.Context(), req.Text)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, err.Error())
			return
		}
		response.Success(c, gin.H{"explanation": explanation})
	})

	// ── POST /documents/:id/interactions ───────────────────────────────────
	documents.POST("/:id/interactions", func(c *gin.Context) {
		response.Success(c, gin.H{"status": response.MsgInteractionRecorded})
	})

	// ── POST /documents/upload ──────────────────────────────────────────────
	documents.POST("/upload", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			response.Error(c, http.StatusUnauthorized, response.ErrInvalidUserID)
			return
		}

		file, err := c.FormFile("file")
		if err != nil {
			response.Error(c, http.StatusBadRequest, response.ErrFileRequired)
			return
		}

		docID := uuid.New()
		filename := fmt.Sprintf("%s_%s", docID.String(), filepath.Base(file.Filename))

		f, err := file.Open()
		if err != nil {
			response.Error(c, http.StatusInternalServerError, response.ErrFailedToReadFile)
			return
		}
		defer f.Close()

		contentType := file.Header.Get("Content-Type")
		if contentType == "" {
			contentType = "application/pdf"
		}

		storagePath, err := storageProv.Upload(c.Request.Context(), fmt.Sprintf("uploads/%s", filename), f, contentType)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, response.ErrUploadFailed)
			return
		}

		_, err = db.ExecContext(c.Request.Context(), `
			INSERT INTO documents (id, user_id, title, storage_path, file_size_bytes, hash, status, processing_state, created_at)
			VALUES ($1, $2, $3, $4, $5, 'PENDING_HASH', 'processing', 'UPLOADING', $6)
		`, docID, userID, file.Filename, storagePath, file.Size, time.Now())
		if err != nil {
			response.Error(c, http.StatusInternalServerError, response.ErrDbSaveFailed)
			return
		}

		go func() {
			processor.ProcessDocument(context.Background(), docID, storagePath)
		}()

		response.Success(c, gin.H{
			"message":     response.MsgDocumentUploaded,
			"document_id": docID.String(),
		})
	})

	// ── GET /documents/history ─────────────────────────────────────────────
	// Expanded: includes author, type, sentence_count, progress
	documents.GET("/history", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			response.Error(c, http.StatusUnauthorized, response.ErrInvalidUserID)
			return
		}

		rows, err := db.QueryContext(c.Request.Context(), `
			SELECT
				d.id, d.title, d.processing_state, d.created_at,
				COALESCE(d.author, ''),
				COALESCE(d.file_type, 'pdf'),
				COALESCE(d.total_pages, 0)::int,
				COALESCE((SELECT COUNT(*) FROM document_sentences ds WHERE ds.document_id = d.id), 0)::int,
				COALESCE(nps.current_sentence_index, 0),
				COALESCE(nps.percentage, 0.0),
				nps.last_listened_at
			FROM documents d
			LEFT JOIN LATERAL (
				SELECT nps2.current_sentence_index, 0.0 as percentage, nps2.updated_at as last_listened_at
				FROM narration_progress nps2
				JOIN narrations n ON n.id = nps2.narration_id
				WHERE n.document_id = d.id AND nps2.user_id = d.user_id
				ORDER BY nps2.updated_at DESC LIMIT 1
			) nps ON true
			WHERE d.user_id = $1
			ORDER BY d.created_at DESC
		`, userID)
		if err != nil {
			// TEMPORARY: Return actual error to debug
			response.Error(c, http.StatusInternalServerError, response.ErrHistoryFetchFailed+": "+err.Error())
			return
		}
		defer rows.Close()

		type ProgressInfo struct {
			SentenceIndex  int        `json:"sentence_index"`
			Percentage     float64    `json:"percentage"`
			LastListenedAt *time.Time `json:"last_listened_at"`
		}
		type HistoryItem struct {
			ID              string       `json:"id"`
			Title           string       `json:"title"`
			ProcessingState string       `json:"processing_state"`
			CreatedAt       time.Time    `json:"created_at"`
			Author          string       `json:"author"`
			Type            string       `json:"type"`
			TotalPages      int          `json:"total_pages"`
			SentenceCount   int          `json:"sentence_count"`
			Progress        ProgressInfo `json:"progress"`
		}

		var history []HistoryItem
		for rows.Next() {
			var item HistoryItem
			if err := rows.Scan(
				&item.ID, &item.Title, &item.ProcessingState, &item.CreatedAt,
				&item.Author, &item.Type, &item.TotalPages, &item.SentenceCount,
				&item.Progress.SentenceIndex, &item.Progress.Percentage, &item.Progress.LastListenedAt,
			); err != nil {
				fmt.Printf("Error scanning history row: %v\n", err)
				continue
			}
			history = append(history, item)
		}
		if history == nil {
			history = []HistoryItem{}
		}

		response.Success(c, gin.H{"history": history})
	})
}
