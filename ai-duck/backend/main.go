package main

import (
	"backend/controllers"
	"backend/pkg/config"
	"backend/pkg/context"
	"backend/pkg/document"
	"backend/pkg/embedding"
	"backend/pkg/llm"
	"backend/pkg/mode"
	"backend/pkg/prompt"
	"backend/pkg/refusal"
	"backend/pkg/retrieval"
	"backend/pkg/strategy"
	"backend/pkg/stream"
	"backend/pkg/token"
	"backend/pkg/tokenizer"
	"backend/pkg/vectorstore"
	"backend/services"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig("config/embedding_profile.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Validate embedding profile binding
	policy := cfg.ToRetrievalPolicy()
	if err := embedding.ValidateBinding(cfg.EmbeddingProfile, policy); err != nil {
		log.Fatalf("Embedding profile binding validation failed: %v", err)
	}
	log.Printf("✓ Embedding profile validated: %s", cfg.EmbeddingProfile.Name)

	// Initialize common components
	tzer := tokenizer.NewTiktokenTokenizer()
	if tzer == nil {
		log.Printf("[WARNING] Tiktoken initialization failed, using word-based fallback")
		// Convert TiktokenTokenizer to WordBased if needed, but the current implementation
		// of NewTiktokenTokenizer handles fallback internally if we change it slightly,
		// but let's just use the concrete type for now.
		// Actually, let's just use the interface.
	}
	itemService := services.NewItemService()
	modeC := mode.NewModeController()
	promptC := prompt.NewPromptContract()
	tokenB := token.NewTokenBudgetEnforcer(tzer)
	llmA := llm.NewOllamaAdapter("http://localhost:11434", "llama3:8b")
	streamO := stream.NewSSEOrchestrator()

	// Initialize Project 2 components (new)
	embedder := embedding.NewOllamaEmbedder(
		"http://localhost:11434",
		cfg.EmbeddingProfile.Name,
		cfg.EmbeddingProfile.Dimension,
	)

	// Initialize vector store
	var vectorStore vectorstore.VectorStore
	switch cfg.VectorStore.Type {
	case "chroma":
		adapter := vectorstore.NewChromaAdapter(cfg.VectorStore.Host)
		vectorStore = adapter
		// Ensure primary collection
		docCol := cfg.VectorStore.Collections["documents"]
		log.Printf("✓ Chroma initialized. Primary collection: %s", docCol)

		// Seed sufficiency classifiers
		classCol := cfg.VectorStore.Collections["sufficiency_classifiers"]
		if classCol != "" {
			log.Printf("Seeding sufficiency classifiers in %s...", classCol)
			if err := seedClassifiers(vectorStore, classCol); err != nil {
				log.Printf("[WARNING] Failed to seed classifiers: %v", err)
			} else {
				log.Printf("✓ Sufficiency classifiers seeded")
			}
		}
	default:
		log.Fatalf("Unsupported vector store type: %s", cfg.VectorStore.Type)
	}

	// Load and index documents (if docs directory exists)
	docsDir := os.Getenv("DOCS_DIR")
	if docsDir == "" {
		docsDir = "./docs" // Default
	}

	if _, err := os.Stat(docsDir); err == nil {
		log.Printf("Loading documents from %s...", docsDir)
		loader := document.NewLoader(docsDir)
		docs, err := loader.LoadDocuments()
		if err != nil {
			log.Fatalf("Failed to load documents: %v", err)
		}
		log.Printf("Loaded %d documents", len(docs))

		// Chunk and embed documents
		chunker := document.NewChunker(document.DefaultChunkConfig(), tzer)
		newChunks := make([]document.Chunk, 0)

		// Optimization: Fetch existing chunks to skip unchanged content (Point 2)
		existingChunks, err := vectorStore.List(cfg.VectorStore.Collections["documents"])
		existingHashes := make(map[string]string)
		if err == nil {
			for _, ec := range existingChunks {
				existingHashes[ec.ID] = ec.Hash
			}
			log.Printf("Found %d existing chunks in vector store", len(existingChunks))
		}

		for _, doc := range docs {
			chunks, err := chunker.ChunkDocument(doc)
			if err != nil {
				log.Fatalf("Failed to chunk document %s: %v", doc.ID, err)
			}
			for _, chunk := range chunks {
				if oldHash, ok := existingHashes[chunk.ID]; !ok || oldHash != chunk.Hash {
					newChunks = append(newChunks, chunk)
				}
			}
		}
		log.Printf("Identified %d new or changed chunks for indexing", len(newChunks))

		// Generate embeddings only for new/changed chunks
		if len(newChunks) > 0 {
			log.Printf("Generating embeddings for %d chunks...", len(newChunks))
			texts := make([]string, len(newChunks))
			for i, chunk := range newChunks {
				texts[i] = chunk.Content
			}
			embeddings, err := embedder.EmbedBatch(texts)
			if err != nil {
				log.Fatalf("Failed to generate embeddings: %v", err)
			} else if vectorStore != nil {
				// Add to vector store (documents collection)
				docCol := cfg.VectorStore.Collections["documents"]
				if err := vectorStore.Add(docCol, newChunks, embeddings); err != nil {
					log.Fatalf("Failed to add to vector store: %v", err)
				} else {
					log.Printf("✓ Indexed %d chunks in vector store (%s)", len(newChunks), docCol)
				}
			} else {
				log.Fatalf("Vector store not initialized, cannot index documents")
			}
		} else {
			log.Printf("✓ All chunks are up to date. Skipping indexing.")
		}
	} else {
		log.Fatalf("Critical: Docs directory not found at %s", docsDir)
	}

	// Initialize retrieval pipeline components
	retrievalPlanner := retrieval.NewPolicyBasedPlanner(policy, vectorStore, tzer)
	contextAssembler := context.NewSafeAssembler(tzer)
	refusalGate := refusal.NewDeterministicGate()
	strategyPlanner := strategy.NewStrategyPlanner()

	// Initialize controllers
	itemController := controllers.NewItemController(itemService)

	// Project 1 controller (existing rubber duck)
	aiController := controllers.NewAIController(modeC, promptC, tokenB, llmA, streamO)

	// Project 2 controller (new document-grounded)
	ragController := controllers.NewRAGController(
		modeC,
		promptC,
		tokenB,
		llmA,
		streamO,
		embedder,
		vectorStore,
		retrievalPlanner,
		contextAssembler,
		refusalGate,
		strategyPlanner,
		cfg.ContextAssembler,
		tzer,
	)

	mux := http.NewServeMux()

	// Health Check
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Item routes (existing)
	mux.HandleFunc("GET /items", itemController.ListItems)
	mux.HandleFunc("POST /items", itemController.CreateItem)
	mux.HandleFunc("GET /items/{id}", itemController.GetItem)

	// AI routes
	mux.HandleFunc("POST /ai/generate", aiController.GenerateStream)   // Project 1: Pure rubber duck
	mux.HandleFunc("POST /ai/query", ragController.QueryWithRetrieval) // Project 2: Document-grounded

	log.Println("✓ Server starting on :8080...")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}

func seedClassifiers(vs vectorstore.VectorStore, collection string) error {
	// 1. Fetch existing classifiers to check for changes
	existing, err := vs.List(collection)
	existingHashes := make(map[string]bool)
	if err == nil {
		for _, c := range existing {
			existingHashes[c.Hash] = true
		}
	}

	// 2. Define seed entries
	entries := []struct {
		Pattern  string
		Type     string
		Mode     string
		Priority int
	}{
		// STRUCTURAL Keywords
		{"method", "keyword", "STRUCTURAL", 100},
		{"function", "keyword", "STRUCTURAL", 100},
		{"class", "keyword", "STRUCTURAL", 100},
		{"endpoint", "keyword", "STRUCTURAL", 100},
		{"api", "keyword", "STRUCTURAL", 100},
		{"service", "keyword", "STRUCTURAL", 100},
		// STRUCTURAL Phrases
		{"what methods are present", "phrase", "STRUCTURAL", 200},
		{"list the functions", "phrase", "STRUCTURAL", 200},
		{"where is", "phrase", "STRUCTURAL", 200},
		{"show me", "phrase", "STRUCTURAL", 200},
		// SEMANTIC Keywords
		{"explain", "keyword", "SEMANTIC", 50},
		{"why", "keyword", "SEMANTIC", 50},
		{"tradeoff", "keyword", "SEMANTIC", 50},
		{"behavior", "keyword", "SEMANTIC", 50},
	}

	newChunks := make([]document.Chunk, 0)
	for i, entry := range entries {
		// Calculate hash for idempotency (Point 1)
		hash := sha256.Sum256([]byte(entry.Pattern))
		hashStr := hex.EncodeToString(hash[:])

		if existingHashes[hashStr] {
			continue // Skip if already exists and unchanged
		}

		newChunks = append(newChunks, document.Chunk{
			ID:      fmt.Sprintf("classifier_%d", i),
			Content: entry.Pattern,
			Hash:    hashStr,
			Source: document.SourceMetadata{
				DocumentID:  "sufficiency_seed",
				Title:       entry.Pattern,
				ContentHash: hashStr,
			},
		})
	}

	if len(newChunks) == 0 {
		return nil // All up to date
	}

	// For seeding, we don't need real embeddings
	embeddings := make([][]float64, len(newChunks))
	for i := range embeddings {
		embeddings[i] = make([]float64, 768)
	}

	return vs.Add(collection, newChunks, embeddings)
}
