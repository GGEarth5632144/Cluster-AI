package main

import (
	"fmt"
	"log"

	"custer-ai-backend/orchestrator"
)

func main() {
	fmt.Println("--- Starting Custer AI System ---")

	mockFilePath := "../Sandbox/mock_error.json"

	err := orchestrator.RunWorkflow(mockFilePath)
	if err != nil {
		log.Fatalf("Workflow execution failed: %v", err)
	}

	fmt.Println("--- Pipeline Completed Successfully ---")
}