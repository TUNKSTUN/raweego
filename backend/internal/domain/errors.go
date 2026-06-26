package domain

import "errors"

// Sentinel domain errors — map to HTTP status codes in response.DomainError()
var (
	ErrNotFound            = errors.New("not found")
	ErrUnauthorized        = errors.New("unauthorized")
	ErrForbidden           = errors.New("forbidden")
	ErrConflict            = errors.New("conflict")
	ErrInsufficientCredits = errors.New("insufficient credits")
	ErrEntitlementDenied   = errors.New("entitlement denied — upgrade your plan")
	ErrUploadLimit         = errors.New("upload limit reached for your plan")
	ErrStorageLimit        = errors.New("storage limit reached for your plan")
	ErrNarrationLimit      = errors.New("narration minutes limit reached for your plan")
	ErrAIRequestLimit      = errors.New("AI request limit reached for your plan")
	ErrInvalidInput        = errors.New("invalid input")
	ErrDocumentTooLarge    = errors.New("document exceeds maximum size limit")
	ErrUnsupportedFormat   = errors.New("unsupported file format")
	ErrProcessingFailed    = errors.New("document processing failed")
	ErrAIDisabled          = errors.New("AI features not enabled — OPENAI_API_KEY missing")
	ErrProviderUnavailable = errors.New("TTS provider unavailable")
	ErrDuplicateRequest    = errors.New("duplicate request — use the cached response")
)

// APIError wraps a domain error with HTTP status and a user-facing code.
type APIError struct {
	StatusCode int
	Code       string
	Message    string
	Err        error
}

func (e *APIError) Error() string { return e.Message }
func (e *APIError) Unwrap() error { return e.Err }

// NewAPIError is a constructor shorthand.
func NewAPIError(status int, code, message string, cause error) *APIError {
	return &APIError{StatusCode: status, Code: code, Message: message, Err: cause}
}
