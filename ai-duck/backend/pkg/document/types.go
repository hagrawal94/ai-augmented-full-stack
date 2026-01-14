package document

// DocumentType represents the type of document
type DocumentType string

const (
	Markdown  DocumentType = "markdown"
	Code      DocumentType = "code"
	DesignDoc DocumentType = "design_doc"
)

// Document represents a loaded document
type Document struct {
	ID      string
	Path    string
	Type    DocumentType
	Title   string
	Content string
}

// Chunk represents a piece of a document with stable identity
type Chunk struct {
	ID         string // stable: hash(docID + offset)
	Content    string
	TokenCount int
	Hash       string // content hash for idempotency
	Source     SourceMetadata
}

// SourceMetadata tracks the origin of a chunk
type SourceMetadata struct {
	DocumentID   string
	DocumentType DocumentType
	Path         string
	Title        string
	StartOffset  int
	EndOffset    int
	ContentHash  string `json:"content_hash"`
}
