package document

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Loader loads documents from the filesystem
type Loader struct {
	baseDir string
}

// NewLoader creates a new document loader
func NewLoader(baseDir string) *Loader {
	return &Loader{baseDir: baseDir}
}

// LoadDocuments loads all supported documents from the base directory
func (l *Loader) LoadDocuments() ([]Document, error) {
	documents := make([]Document, 0)

	err := filepath.WalkDir(l.baseDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip directories
		if d.IsDir() {
			return nil
		}

		// Determine document type by extension
		docType, supported := getDocumentType(path)
		if !supported {
			return nil // Skip unsupported files
		}

		// Read file content
		content, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("reading file %s: %w", path, err)
		}

		// Generate document ID from relative path
		relPath, err := filepath.Rel(l.baseDir, path)
		if err != nil {
			relPath = path
		}
		docID := generateDocID(relPath)

		// Extract title (filename without extension)
		title := strings.TrimSuffix(d.Name(), filepath.Ext(d.Name()))

		doc := Document{
			ID:      docID,
			Path:    relPath,
			Type:    docType,
			Title:   title,
			Content: string(content),
		}

		documents = append(documents, doc)
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("walking directory: %w", err)
	}

	return documents, nil
}

// getDocumentType determines document type from file extension
func getDocumentType(path string) (DocumentType, bool) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".md", ".markdown":
		return Markdown, true
	case ".go", ".py", ".js", ".ts", ".java", ".cpp", ".c", ".rs":
		return Code, true
	case ".txt":
		return DesignDoc, true
	default:
		return "", false
	}
}

// generateDocID creates a stable document ID from path
func generateDocID(path string) string {
	// Normalize path separators
	normalized := filepath.ToSlash(path)
	// Replace special characters
	normalized = strings.ReplaceAll(normalized, "/", "_")
	normalized = strings.ReplaceAll(normalized, ".", "_")
	return normalized
}
