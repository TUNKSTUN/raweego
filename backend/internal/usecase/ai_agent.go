package usecase

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/sashabaranov/go-openai"
)

type AIAgentService struct {
	db     *sql.DB
	client *openai.Client
}

func NewAIAgentService(db *sql.DB) *AIAgentService {
	apiKey := os.Getenv("OPENAI_API_KEY")
	var client *openai.Client
	if apiKey != "" {
		client = openai.NewClient(apiKey)
	} else {
		log.Println("Warning: OPENAI_API_KEY not set. AI Agent features will be disabled.")
	}
	return &AIAgentService{db: db, client: client}
}

func (s *AIAgentService) IsEnabled() bool {
	// Enabled if either OpenAI is configured OR Groq key is present for Python script
	return s.client != nil || os.Getenv("GROQ_KEY") != ""
}

func (s *AIAgentService) runGroqAgent(ctx context.Context, payload map[string]interface{}) ([]byte, error) {
	llmopsURL := os.Getenv("LLMOPS_URL")
	if llmopsURL == "" {
		llmopsURL = "http://localhost:8001"
	}

	inputBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, llmopsURL+"/", bytes.NewReader(inputBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{
		Timeout: 60 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("llmops service request failed: %w", err)
	}
	defer resp.Body.Close()

	output, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("llmops service returned error %d: %s", resp.StatusCode, string(output))
	}

	return output, nil
}

// GenerateDocumentInsights creates summaries and performs web research for a document.
// This is meant to be run asynchronously after a document is processed.
func (s *AIAgentService) GenerateDocumentInsights(ctx context.Context, documentID uuid.UUID) error {
	if !s.IsEnabled() {
		return fmt.Errorf("AI Agent is disabled")
	}

	// Fetch sample text from document (e.g. first 50 sentences) to avoid massive context windows for MVP
	var title string
	err := s.db.QueryRowContext(ctx, "SELECT title FROM documents WHERE id = $1", documentID).Scan(&title)
	if err != nil {
		return err
	}

	rows, err := s.db.QueryContext(ctx, "SELECT text FROM document_sentences WHERE document_id = $1 ORDER BY sentence_index ASC LIMIT 20", documentID)
	if err != nil {
		return err
	}
	defer rows.Close()

	var sampleText string
	for rows.Next() {
		var text string
		if err := rows.Scan(&text); err != nil {
			return err
		}
		sampleText += text + " "
	}

	// 1. Generate Global Summary via Groq
	summaryPayload := map[string]interface{}{
		"title":  title,
		"text":   sampleText,
		"action": "insights",
	}
	summaryOutput, err := s.runGroqAgent(ctx, summaryPayload)
	if err != nil {
		return fmt.Errorf("failed to generate global summary: %w", err)
	}

	var summaryResult map[string]interface{}
	var globalSummary string
	if err := json.Unmarshal(summaryOutput, &summaryResult); err == nil && summaryResult["summary"] != nil {
		globalSummary = summaryResult["summary"].(string)
	} else if err == nil && summaryResult["text"] != nil {
		globalSummary = summaryResult["text"].(string)
	} else {
		globalSummary = string(summaryOutput)
	}

	// 2. Mock Web Research via Groq
	researchPayload := map[string]interface{}{
		"title":   title,
		"summary": globalSummary,
		"action":  "insights_research",
	}
	researchOutput, err := s.runGroqAgent(ctx, researchPayload)

	var researchBriefJSON []byte
	if err == nil {
		var researchResult map[string]interface{}
		var researchContext string
		if err := json.Unmarshal(researchOutput, &researchResult); err == nil && researchResult["text"] != nil {
			researchContext = researchResult["text"].(string)
		} else {
			researchContext = string(researchOutput)
		}

		researchBriefMap := map[string]string{
			"context": researchContext,
			"source":  "Groq LLM Knowledge Base",
		}
		researchBriefJSON, _ = json.Marshal(researchBriefMap)
	} else {
		researchBriefJSON = []byte("{}")
	}

	// 3. Save to DB
	query := `
			INSERT INTO document_insights (document_id, global_summary, research_brief, chapter_summaries)
			VALUES ($1, $2, $3, '[]')
			ON CONFLICT (document_id) DO UPDATE 
			SET global_summary = EXCLUDED.global_summary,
			    research_brief = EXCLUDED.research_brief,
			    updated_at = NOW()
		`
	_, err = s.db.ExecContext(ctx, query, documentID, globalSummary, researchBriefJSON)
	return err
}

// ExplainText provides a simplified explanation for a complex snippet.
func (s *AIAgentService) ExplainText(ctx context.Context, text string) (string, error) {
	if !s.IsEnabled() {
		return "", fmt.Errorf("AI Agent is disabled")
	}

	payload := map[string]interface{}{
		"text":   text,
		"action": "explain",
	}

	output, err := s.runGroqAgent(ctx, payload)
	if err != nil {
		return "", err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(output, &result); err == nil && result["text"] != nil {
		return result["text"].(string), nil
	}
	return string(output), nil
}

// GenerateSummary creates structured summaries for a document.
// summaryType: "full", "key_points", "chapter"
func (s *AIAgentService) GenerateSummary(ctx context.Context, documentID uuid.UUID, summaryType string) (map[string]interface{}, error) {
	if !s.IsEnabled() {
		return nil, fmt.Errorf("AI Agent is disabled")
	}

	var title string
	_ = s.db.QueryRowContext(ctx, "SELECT title FROM documents WHERE id = $1", documentID).Scan(&title)

	rows, err := s.db.QueryContext(ctx,
		"SELECT text FROM document_sentences WHERE document_id = $1 ORDER BY sentence_index ASC LIMIT 100",
		documentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sampleText strings.Builder
	for rows.Next() {
		var text string
		if err := rows.Scan(&text); err != nil {
			continue
		}
		sampleText.WriteString(text)
		sampleText.WriteString(" ")
	}

	payload := map[string]interface{}{
		"title":        title,
		"text":         sampleText.String(),
		"summary_type": summaryType,
		"action":       "summary",
	}

	output, err := s.runGroqAgent(ctx, payload)
	if err != nil {
		return nil, fmt.Errorf("failed to generate summary via groq: %w", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(output, &result); err != nil {
		// If JSON parse fails, wrap the raw text
		result = map[string]interface{}{"summary": string(output)}
	}
	result["type"] = summaryType
	result["document_id"] = documentID.String()
	result["generated_at"] = time.Now().UTC()

	return result, nil
}

// StudyContent holds generated study materials.
type StudyContent struct {
	Type        string        `json:"type"`
	DocumentID  string        `json:"document_id"`
	GeneratedAt time.Time     `json:"generated_at"`
	Items       []interface{} `json:"items"`
}

// GenerateStudyContent produces flashcards, MCQs, or interview questions.
// contentType: "flashcards", "mcq", "interview"
func (s *AIAgentService) GenerateStudyContent(ctx context.Context, documentID uuid.UUID, contentType string) (*StudyContent, error) {
	if !s.IsEnabled() {
		return nil, fmt.Errorf("AI Agent is disabled")
	}

	var title string
	_ = s.db.QueryRowContext(ctx, "SELECT title FROM documents WHERE id = $1", documentID).Scan(&title)

	rows, err := s.db.QueryContext(ctx,
		"SELECT text FROM document_sentences WHERE document_id = $1 ORDER BY sentence_index ASC LIMIT 80",
		documentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sampleText strings.Builder
	for rows.Next() {
		var text string
		if err := rows.Scan(&text); err != nil {
			continue
		}
		sampleText.WriteString(text)
		sampleText.WriteString(" ")
	}

	payload := map[string]interface{}{
		"title":        title,
		"text":         sampleText.String(),
		"content_type": contentType,
		"action":       "study",
	}

	output, err := s.runGroqAgent(ctx, payload)
	if err != nil {
		return nil, fmt.Errorf("failed to generate study content via groq: %w", err)
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(output, &raw); err != nil {
		return nil, fmt.Errorf("failed to parse study content JSON: %w", err)
	}

	items, _ := raw["items"].([]interface{})
	return &StudyContent{
		Type:        contentType,
		DocumentID:  documentID.String(),
		GeneratedAt: time.Now().UTC(),
		Items:       items,
	}, nil
}

// AskDocumentResult holds the Q&A response.
type AskDocumentResult struct {
	Question   string   `json:"question"`
	Answer     string   `json:"answer"`
	References []string `json:"references"`
}

// AskDocument answers a user question based on the document content using keyword retrieval + LLM.
func (s *AIAgentService) AskDocument(ctx context.Context, documentID uuid.UUID, question string) (*AskDocumentResult, error) {
	if !s.IsEnabled() {
		return nil, fmt.Errorf("AI Agent is disabled")
	}

	// 1. Retrieve relevant sentences via keyword search (Phase 1 — no pgvector needed)
	searchQuery := `
		SELECT text FROM document_sentences
		WHERE document_id = $1
		AND text ILIKE $2
		ORDER BY sentence_index ASC
		LIMIT 10
	`
	likePattern := "%" + strings.ReplaceAll(question, " ", "%") + "%"
	rows, err := s.db.QueryContext(ctx, searchQuery, documentID, likePattern)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contextChunks []string
	for rows.Next() {
		var text string
		if err := rows.Scan(&text); err != nil {
			continue
		}
		contextChunks = append(contextChunks, text)
	}

	// Fallback: if no keyword matches, grab first 30 sentences
	if len(contextChunks) == 0 {
		fallbackRows, err := s.db.QueryContext(ctx,
			"SELECT text FROM document_sentences WHERE document_id = $1 ORDER BY sentence_index ASC LIMIT 15",
			documentID)
		if err != nil {
			return nil, err
		}
		defer fallbackRows.Close()
		for fallbackRows.Next() {
			var text string
			if err := fallbackRows.Scan(&text); err != nil {
				continue
			}
			contextChunks = append(contextChunks, text)
		}
	}

	context := strings.Join(contextChunks, " ")

	payload := map[string]interface{}{
		"text":     context,
		"question": question,
		"action":   "ask",
	}

	output, err := s.runGroqAgent(ctx, payload)
	if err != nil {
		return nil, fmt.Errorf("failed to ask question via groq: %w", err)
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(output, &raw); err != nil {
		// Fallback: return raw text
		return &AskDocumentResult{
			Question:   question,
			Answer:     string(output),
			References: []string{},
		}, nil
	}

	answer, _ := raw["answer"].(string)
	refs := []string{}
	if rawRefs, ok := raw["references"].([]interface{}); ok {
		for _, r := range rawRefs {
			if s, ok := r.(string); ok {
				refs = append(refs, s)
			}
		}
	}
	log.Printf("AskDocument: answered question for doc %s", documentID)

	return &AskDocumentResult{
		Question:   question,
		Answer:     answer,
		References: refs,
	}, nil
}

// GeneratePodcastScript uses the AI to create a conversational podcast dialogue and stores it in the database.
func (s *AIAgentService) GeneratePodcastScript(ctx context.Context, documentID uuid.UUID, podcastID uuid.UUID) error {
	if !s.IsEnabled() {
		return fmt.Errorf("AI Agent is disabled")
	}

	// Fetch document text sample for the podcast
	var title string
	_ = s.db.QueryRowContext(ctx, "SELECT title FROM documents WHERE id = $1", documentID).Scan(&title)

	rows, err := s.db.QueryContext(ctx,
		"SELECT text FROM document_sentences WHERE document_id = $1 ORDER BY sentence_index ASC LIMIT 150",
		documentID)
	if err != nil {
		return err
	}
	defer rows.Close()

	var sampleText strings.Builder
	for rows.Next() {
		var text string
		if err := rows.Scan(&text); err != nil {
			continue
		}
		sampleText.WriteString(text)
		sampleText.WriteString(" ")
	}

	payload := map[string]interface{}{
		"title":  title,
		"text":   sampleText.String(),
		"action": "podcast_script",
	}

	output, err := s.runGroqAgent(ctx, payload)
	if err != nil {
		return fmt.Errorf("failed to generate podcast script via groq: %w", err)
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(output, &raw); err != nil {
		return fmt.Errorf("failed to parse podcast script JSON: %w", err)
	}

	dialogues, ok := raw["dialogues"].([]interface{})
	if !ok {
		return fmt.Errorf("invalid podcast script format: missing dialogues array")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for i, item := range dialogues {
		lineMap, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		speaker, _ := lineMap["speaker"].(string)
		text, _ := lineMap["text"].(string)

		if speaker == "" || text == "" {
			continue
		}

		_, err = tx.ExecContext(ctx,
			"INSERT INTO podcast_dialogues (podcast_id, line_index, speaker_name, text_content) VALUES ($1, $2, $3, $4)",
			podcastID, i, speaker, text)
		if err != nil {
			return err
		}
	}

	_, err = tx.ExecContext(ctx, "UPDATE podcasts SET status = 'READY' WHERE id = $1", podcastID)
	if err != nil {
		return err
	}

	return tx.Commit()
}
