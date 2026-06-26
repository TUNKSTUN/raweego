package usecase

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/ledongthuc/pdf"
	"github.com/raweego/backend/internal/infrastructure/queue"
)

type DocumentLine struct {
	Index   int    `json:"index"`
	Content string `json:"content"`
}

type DocumentChapter struct {
	ID    string         `json:"id"`
	Title string         `json:"title"`
	Lines []DocumentLine `json:"lines"`
}

// DocumentProcessor handles the orchestration of splitting uploaded documents
// into logical chunks and enqueuing them into the isolated VoiceGenerationQueue.
type DocumentProcessor struct {
	db       *sql.DB
	queue    *queue.PostgresQueue
	aiAgent  *AIAgentService
	notifSvc *NotificationService
}

// NewDocumentProcessor creates a new processor service.
func NewDocumentProcessor(db *sql.DB, q *queue.PostgresQueue, aiAgent *AIAgentService, notifSvc *NotificationService) *DocumentProcessor {
	return &DocumentProcessor{db: db, queue: q, aiAgent: aiAgent, notifSvc: notifSvc}
}

// ProcessDocument handles text extraction, tokenization, and aggressive pre-generation
// ProcessDocument is the entry point after a document is uploaded.
// It parses the PDF structure and enqueues the extracted text to the PostgresQueue.
func (dp *DocumentProcessor) ProcessDocument(ctx context.Context, docID uuid.UUID, filePath string) error {
	log.Printf("Starting processing engine for document: %s", docID)

	// 1. Parse Structure
	chapters, err := dp.ParsePDFStructure(ctx, docID, filePath)
	if err != nil {
		return fmt.Errorf("failed to extract and structure PDF: %w", err)
	}

	// 1b. Persist parsed sentences and update word count
	err = dp.saveDocumentSentences(ctx, docID, chapters)
	if err != nil {
		log.Printf("Warning: failed to persist document sentences: %v", err)
	}

	// 1c. Extract and save ToC
	var toc []map[string]interface{}
	for _, ch := range chapters {
		toc = append(toc, map[string]interface{}{
			"id":    ch.ID,
			"title": ch.Title,
		})
	}
	tocBytes, _ := json.Marshal(toc)
	_, err = dp.db.ExecContext(ctx, "UPDATE documents SET toc = $1 WHERE id = $2", tocBytes, docID)
	if err != nil {
		log.Printf("Warning: failed to update document TOC: %v", err)
	}

	// 2. Fetch or Create Narration
	var voicePackID uuid.UUID
	err = dp.db.QueryRowContext(ctx, `SELECT id FROM voice_packs WHERE is_active = true ORDER BY created_at ASC LIMIT 1`).Scan(&voicePackID)
	if err != nil {
		log.Printf("Warning: No active voice packs found: %v", err)
	} else {
		var narrationID uuid.UUID
		err = dp.db.QueryRowContext(ctx, `
			INSERT INTO narrations (document_id, voice_pack_id, status) 
			VALUES ($1, $2, 'CREATED') 
			ON CONFLICT (document_id, voice_pack_id) DO UPDATE SET status = 'QUEUED'
			RETURNING id
		`, docID, voicePackID).Scan(&narrationID)

		if err == nil {
			dp.db.ExecContext(ctx, `UPDATE narrations SET status = 'QUEUED' WHERE id = $1`, narrationID)

			// 3. Queue Chunks based on the parsed structure
			log.Printf("Orchestrating queue for Narration %s based on %d chapters", narrationID, len(chapters))
			dp.enqueueParsedChapters(ctx, narrationID, chapters)

			dp.db.ExecContext(ctx, `UPDATE narrations SET status = 'PARTIALLY_READY' WHERE id = $1`, narrationID)
			dp.db.ExecContext(ctx, `UPDATE documents SET processing_state = 'READY' WHERE id = $1`, docID)
		}
	}

	// Trigger AI Insights Generation in the background
	if dp.aiAgent != nil && dp.aiAgent.IsEnabled() {
		go func() {
			log.Printf("Triggering AI Insights generation for document %s", docID)
			err := dp.aiAgent.GenerateDocumentInsights(context.Background(), docID)
			if err != nil {
				log.Printf("Failed to generate AI insights for document %s: %v", docID, err)
			}
		}()
	}

	log.Printf("Engine successfully orchestrated chunks for document %s", docID)

	// Send push notification: document is ready
	if dp.notifSvc != nil {
		var userID uuid.UUID
		var docTitle string
		if err := dp.db.QueryRowContext(ctx,
			`SELECT user_id, title FROM documents WHERE id = $1`, docID,
		).Scan(&userID, &docTitle); err == nil {
			go dp.notifSvc.NotifyDocumentReady(context.Background(), userID, docID.String(), docTitle)
		}
	}

	return nil
}

// enqueueParsedChapters breaks down the structured chapters into database rows and queues them
func (dp *DocumentProcessor) enqueueParsedChapters(ctx context.Context, narrationID uuid.UUID, chapters []DocumentChapter) {
	chunkCount := 0

	for _, chapter := range chapters {
		if len(chapter.Lines) == 0 {
			continue
		}

		// Insert the chapter/chunk record
		var chunkID uuid.UUID

		insertQuery := `
			INSERT INTO audio_chunks (narration_id, start_sentence, end_sentence, status)
			VALUES ($1, $2, $3, 'pending')
			RETURNING id
		`
		err := dp.db.QueryRowContext(ctx, insertQuery, narrationID, chapter.Lines[0].Index, chapter.Lines[len(chapter.Lines)-1].Index).Scan(&chunkID)
		if err != nil {
			log.Printf("Failed to insert chunk for chapter %s: %v", chapter.Title, err)
			continue
		}

		// Combine lines for generation payload
		var payload strings.Builder
		for _, l := range chapter.Lines {
			payload.WriteString(l.Content)
			payload.WriteString(" ")
		}

		// Queue for generation
		priority := 10 // Background
		if chunkCount < 5 {
			priority = 50 // Warm Cache - high priority for first few chapters
		}

		err = dp.queue.EnqueueWithPriority(ctx, chunkID, payload.String(), priority)
		if err != nil {
			log.Printf("Failed to enqueue chapter chunk %s: %v", chunkID, err)
		}

		chunkCount++
	}
}

// saveDocumentSentences persists extracted text lines to the database
func (dp *DocumentProcessor) saveDocumentSentences(ctx context.Context, docID uuid.UUID, chapters []DocumentChapter) error {
	tx, err := dp.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, "INSERT INTO document_sentences (document_id, sentence_index, text, chapter_index) VALUES ($1, $2, $3, $4)")
	if err != nil {
		return err
	}
	defer stmt.Close()
	
	wordCount := 0

	for chapterIdx, chapter := range chapters {
		for _, line := range chapter.Lines {
			words := len(strings.Fields(line.Content))
			wordCount += words
			_, err = stmt.ExecContext(ctx, docID, line.Index, line.Content, chapterIdx)
			if err != nil {
				return err
			}
		}
	}
	
	_, err = tx.ExecContext(ctx, "UPDATE documents SET word_count = $1 WHERE id = $2", wordCount, docID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// transformURLs converts web links into spoken text
func transformURLs(text string) string {
	urlRegex := regexp.MustCompile(`https?://(?:www\.)?([a-zA-Z0-9.-]+)[^\s]*`)
	// Quick hack to change example.com to example dot com
	return urlRegex.ReplaceAllStringFunc(text, func(m string) string {
		matches := urlRegex.FindStringSubmatch(m)
		if len(matches) > 1 {
			domain := strings.ReplaceAll(matches[1], ".", " dot ")
			return fmt.Sprintf("Visit %s", domain)
		}
		return m
	})
}

// ParsePDFStructure physically reads a PDF file line by line and groups into chapters.
func (dp *DocumentProcessor) ParsePDFStructure(ctx context.Context, docID uuid.UUID, filePath string) ([]DocumentChapter, error) {
	if filePath == "" {
		return dp.mockParsePDFStructure(docID), nil
	}

	f, r, err := pdf.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open pdf: %w", err)
	}
	defer f.Close()

	totalPage := r.NumPage()
	_, _ = dp.db.ExecContext(ctx, "UPDATE documents SET total_pages = $1 WHERE id = $2", totalPage, docID)
	
	var chapters []DocumentChapter
	var currentLines []DocumentLine

	currentChapter := DocumentChapter{
		ID:    "ch-1",
		Title: "Beginning",
	}

	lineIndex := 0
	pagesSinceLastChunk := 0
	
	hasFoundFirstChapter := false
	if totalPage <= 10 {
		hasFoundFirstChapter = true
	}

	pageRegex := regexp.MustCompile(`(?i)^\s*(Page\s*)?\d+\s*$`)
	romanRegex := regexp.MustCompile(`(?i)^[ivxlcdm]+\.?$`)
	tocRegex := regexp.MustCompile(`\.{4,}`)
	chapterRegex := regexp.MustCompile(`(?i)^(\d+\.?\s+[A-Z]|[IVX]+\.\s+[A-Z]|Chapter\s+\d+|Section\s+\d+|Part\s+[IVX]+|Appendix|Preface|Introduction|Conclusion)`)

	var hyphenBuffer string

	for pageIndex := 1; pageIndex <= totalPage; pageIndex++ {
		p := r.Page(pageIndex)
		if p.V.IsNull() {
			continue
		}

		text, err := p.GetPlainText(nil)
		if err != nil {
			log.Printf("Warning: failed to get plain text for page %d: %v", pageIndex, err)
			continue
		}

		pagesSinceLastChunk++
		
		// Collapse excessive newlines first
		text = regexp.MustCompile(`\n{3,}`).ReplaceAllString(text, "\n\n")
		lines := strings.Split(text, "\n")
		
		// Clean lines: handle page numbers, symbols, TOCs, columns
		var cleanLines []string
		for i, lineContent := range lines {
			trimmed := strings.TrimSpace(lineContent)
			if trimmed == "" {
				continue
			}
			
			// Top or bottom 3 lines might be page numbers
			if (i < 3 || i > len(lines)-4) && (pageRegex.MatchString(trimmed) || romanRegex.MatchString(trimmed)) {
				continue
			}

			// Drop Table of Contents completely
			if tocRegex.MatchString(trimmed) {
				continue
			}

			// Handle multi-column massive spaces by forcing a sentence break
			if strings.Contains(trimmed, "     ") {
				trimmed = regexp.MustCompile(`\s{4,}`).ReplaceAllString(trimmed, ". ")
			}

			// Sanitize bullet points
			trimmed = strings.ReplaceAll(trimmed, "•", ",")
			trimmed = strings.ReplaceAll(trimmed, "▪", ",")
			trimmed = strings.ReplaceAll(trimmed, "◦", ",")
			trimmed = strings.ReplaceAll(trimmed, "■", ",")
			trimmed = strings.ReplaceAll(trimmed, "✓", "checkmark")
			trimmed = strings.ReplaceAll(trimmed, "→", "then")

			// Transform URLs
			trimmed = transformURLs(trimmed)

			cleanLines = append(cleanLines, trimmed)
		}

		if !hasFoundFirstChapter {
			for _, trimmed := range cleanLines {
				if len(trimmed) < 60 && chapterRegex.MatchString(trimmed) {
					hasFoundFirstChapter = true
					break
				}
			}

			if hasFoundFirstChapter {
				currentLines = []DocumentLine{}
				chapters = []DocumentChapter{}
				pagesSinceLastChunk = 0
				currentChapter = DocumentChapter{
					ID:    "ch-1",
					Title: "Beginning",
				}
			} else if pageIndex > 3 {
				// Fallback: If 3 pages pass and no chapter is found, just start capturing everything.
				hasFoundFirstChapter = true
			} else {
				continue
			}
		}

		isNewChapter := false
		var newChapterTitle string

		for _, trimmed := range cleanLines {
			if len(trimmed) < 60 && chapterRegex.MatchString(trimmed) {
				isNewChapter = true
				newChapterTitle = trimmed
			}

			if isNewChapter {
				if len(currentLines) > 0 {
					currentChapter.Lines = currentLines
					chapters = append(chapters, currentChapter)
				}
				currentChapter = DocumentChapter{
					ID:    fmt.Sprintf("ch-%d", len(chapters)+1),
					Title: newChapterTitle,
				}
				currentLines = []DocumentLine{}
				pagesSinceLastChunk = 0
				isNewChapter = false
			}

			// Hyphen Stitching Logic
			if strings.HasSuffix(trimmed, "-") {
				hyphenBuffer += strings.TrimSuffix(trimmed, "-")
				continue // Do not push line yet
			}

			finalLine := hyphenBuffer + trimmed
			hyphenBuffer = ""

			currentLines = append(currentLines, DocumentLine{
				Index:   lineIndex,
				Content: finalLine,
			})
			lineIndex++
		}

		if len(currentLines) >= 30 {
			currentChapter.Lines = currentLines
			chapters = append(chapters, currentChapter)

			currentChapter = DocumentChapter{
				ID:    fmt.Sprintf("ch-%d", len(chapters)+1),
				Title: fmt.Sprintf("Part %d", len(chapters)+1),
			}
			currentLines = []DocumentLine{}
			pagesSinceLastChunk = 0
		}
	}

	if hyphenBuffer != "" {
		currentLines = append(currentLines, DocumentLine{
			Index:   lineIndex,
			Content: hyphenBuffer,
		})
	}

	if len(currentLines) > 0 {
		currentChapter.Lines = currentLines
		chapters = append(chapters, currentChapter)
	}

	return chapters, nil
}

func (dp *DocumentProcessor) mockParsePDFStructure(docID uuid.UUID) []DocumentChapter {
	return []DocumentChapter{
		{
			ID:    "ch-1",
			Title: "Chapter 1: The Beginning",
			Lines: []DocumentLine{
				{Index: 0, Content: "This is the very first line of the PDF document."},
				{Index: 1, Content: "It sets the stage for everything that follows."},
			},
		},
	}
}
