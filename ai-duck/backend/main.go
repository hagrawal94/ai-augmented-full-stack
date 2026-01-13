package main

import (
	"backend/controllers"
	"backend/pkg/llm"
	"backend/pkg/mode"
	"backend/pkg/prompt"
	"backend/pkg/stream"
	"backend/pkg/token"
	"backend/services"
	"log"
	"net/http"
)

func main() {
	// Initialize Service
	itemService := services.NewItemService()
	// Initialize AI Layers
	modeC := mode.NewModeController()
	promptC := prompt.NewPromptContract()
	tokenB := token.NewTokenBudgetEnforcer()
	llmA := llm.NewOllamaAdapter("http://localhost:11434", "llama3:8b")
	streamO := stream.NewSSEOrchestrator()

	// Initialize Controller
	itemController := controllers.NewItemController(itemService)
	aiController := controllers.NewAIController(modeC, promptC, tokenB, llmA, streamO)

	mux := http.NewServeMux()

	// Health Check
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Register Controller Routes
	mux.HandleFunc("GET /items", itemController.ListItems)
	mux.HandleFunc("POST /items", itemController.CreateItem)
	mux.HandleFunc("GET /items/{id}", itemController.GetItem)

	// AI Routes
	mux.HandleFunc("POST /ai/generate", aiController.GenerateStream)

	log.Println("Server starting on :8080...")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
