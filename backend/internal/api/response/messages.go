package response

// Standard API Response Messages
const (
	// Generic Errors
	ErrUnauthorized          = "Unauthorized"
	ErrInvalidUserID         = "Invalid user ID"
	ErrInvalidRequestPayload = "Invalid request payload"
	ErrInternalServer        = "Internal server error"
	
	// Document Errors & Messages
	ErrInvalidDocumentID     = "Invalid document ID"
	ErrDocumentNotFound      = "Document not found"
	ErrSentenceNotFound      = "Sentence not found"
	ErrFileRequired          = "File is required"
	ErrFailedToReadFile      = "Failed to read file"
	ErrUploadFailed          = "Failed to upload file to storage"
	ErrDbSaveFailed          = "Failed to save document record"
	ErrHistoryFetchFailed    = "Failed to fetch history"
	MsgDocumentDeleted       = "Document deleted"
	MsgDocumentUploaded      = "File uploaded successfully, processing started"
	MsgInteractionRecorded   = "Interaction recorded"

	// Voice/Podcast Errors & Messages
	ErrFreeTierExhausted     = "Free server-side TTS chunks exhausted. Please upgrade or use client-side TTS."
	MsgPodcastStarted        = "Podcast generation started successfully"

	// Bookmark Errors & Messages
	ErrInvalidBookmarkID     = "Invalid bookmark ID"
	MsgBookmarkCreated       = "Bookmark created"
	MsgBookmarkDeleted       = "Bookmark deleted"
	MsgNoteSaved             = "Note saved"
	MsgNoteDeleted           = "Note deleted"
)
