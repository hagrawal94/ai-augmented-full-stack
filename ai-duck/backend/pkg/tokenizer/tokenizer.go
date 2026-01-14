package tokenizer

import (
	"log"
	"strings"

	"github.com/pkoukk/tiktoken-go"
)

// Tokenizer defines the interface for token counting and text manipulation
type Tokenizer interface {
	CountTokens(text string) int
	// TruncateTokens returns a prefix of the text that contains at most maxTokens
	TruncateTokens(text string, maxTokens int) string
	// SliceByTokens returns a slice of the text starting at startToken and ending at endToken
	SliceByTokens(text string, startToken, endToken int) (string, error)
	// Normalize cleans and standardizes text
	Normalize(text string) string
}

// TiktokenTokenizer uses OpenAI's tiktoken library (pure Go)
type TiktokenTokenizer struct {
	encoding *tiktoken.Tiktoken
}

// NewTiktokenTokenizer creates a high-accuracy tokenizer
func NewTiktokenTokenizer() *TiktokenTokenizer {
	encoding, err := tiktoken.GetEncoding("cl100k_base")
	if err != nil {
		log.Printf("[WARNING] Failed to load cl100k_base encoding: %v. Falling back to simple tokenizer.", err)
		return nil
	}
	return &TiktokenTokenizer{encoding: encoding}
}

func (t *TiktokenTokenizer) CountTokens(text string) int {
	if t.encoding == nil {
		return len(strings.Fields(text))
	}
	tokens := t.encoding.Encode(text, nil, nil)
	return len(tokens)
}

func (t *TiktokenTokenizer) TruncateTokens(text string, maxTokens int) string {
	if t.encoding == nil {
		words := strings.Fields(text)
		if len(words) <= maxTokens {
			return text
		}
		return strings.Join(words[:maxTokens], " ")
	}
	tokens := t.encoding.Encode(text, nil, nil)
	if len(tokens) <= maxTokens {
		return text
	}
	return t.encoding.Decode(tokens[:maxTokens])
}

func (t *TiktokenTokenizer) SliceByTokens(text string, startToken, endToken int) (string, error) {
	if t.encoding == nil {
		words := strings.Fields(text)
		if startToken >= len(words) {
			return "", nil
		}
		if endToken > len(words) {
			endToken = len(words)
		}
		return strings.Join(words[startToken:endToken], " "), nil
	}
	tokens := t.encoding.Encode(text, nil, nil)
	if startToken >= len(tokens) {
		return "", nil
	}
	if endToken > len(tokens) {
		endToken = len(tokens)
	}
	return t.encoding.Decode(tokens[startToken:endToken]), nil
}

func (t *TiktokenTokenizer) Normalize(text string) string {
	return strings.ToLower(strings.TrimSpace(text))
}

// WordBasedTokenizer provides a simple word-count based estimate
type WordBasedTokenizer struct{}

func NewWordBasedTokenizer() *WordBasedTokenizer {
	return &WordBasedTokenizer{}
}

func (t *WordBasedTokenizer) CountTokens(text string) int {
	words := strings.Fields(text)
	return int(float64(len(words)) * 1.33)
}

func (t *WordBasedTokenizer) TruncateTokens(text string, maxTokens int) string {
	words := strings.Fields(text)
	maxWords := int(float64(maxTokens) / 1.33)
	if len(words) <= maxWords {
		return text
	}
	return strings.Join(words[:maxWords], " ")
}

func (t *WordBasedTokenizer) SliceByTokens(text string, startToken, endToken int) (string, error) {
	words := strings.Fields(text)
	maxStart := int(float64(startToken) / 1.33)
	maxEnd := int(float64(endToken) / 1.33)
	if maxStart >= len(words) {
		return "", nil
	}
	if maxEnd > len(words) {
		maxEnd = len(words)
	}
	return strings.Join(words[maxStart:maxEnd], " "), nil
}

func (t *WordBasedTokenizer) Normalize(text string) string {
	return strings.ToLower(strings.TrimSpace(text))
}
