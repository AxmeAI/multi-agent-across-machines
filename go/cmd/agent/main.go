// Analyzer agent - Go SSE listener.
//
// Listens for intents via SSE. Simulates anomaly detection on server logs
// and resumes with results. The workflow then forwards to the summarizer
// agent on a different machine.
//
// Usage:
//
//	export AXME_API_KEY="<agent-key>"
//	go run ./cmd/agent/
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/AxmeAI/axme-sdk-go/axme"
)

const agentAddress = "analyzer-agent-demo"

func handleIntent(ctx context.Context, client *axme.Client, intentID string) error {
	intentData, err := client.GetIntent(ctx, intentID, axme.RequestOptions{})
	if err != nil {
		return fmt.Errorf("get intent: %w", err)
	}

	intent, _ := intentData["intent"].(map[string]any)
	if intent == nil {
		intent = intentData
	}
	payload, _ := intent["payload"].(map[string]any)
	if payload == nil {
		payload = map[string]any{}
	}
	if pp, ok := payload["parent_payload"].(map[string]any); ok {
		payload = pp
	}

	jobID, _ := payload["job_id"].(string)
	if jobID == "" {
		jobID = "unknown"
	}
	dataset, _ := payload["dataset"].(string)
	if dataset == "" {
		dataset = "unknown"
	}
	analysisType, _ := payload["analysis_type"].(string)
	if analysisType == "" {
		analysisType = "unknown"
	}
	timeRange, _ := payload["time_range"].(string)
	if timeRange == "" {
		timeRange = "unknown"
	}

	fmt.Printf("  Job: %s\n", jobID)
	fmt.Printf("  Dataset: %s\n", dataset)
	fmt.Printf("  Analysis: %s\n", analysisType)
	fmt.Printf("  Time range: %s\n", timeRange)

	fmt.Println("  Scanning server logs...")
	time.Sleep(1 * time.Second)

	fmt.Println("  Detecting anomalies...")
	time.Sleep(1 * time.Second)

	fmt.Println("  Found 12 anomalies")
	time.Sleep(1 * time.Second)

	result := map[string]any{
		"action":          "complete",
		"job_id":          jobID,
		"anomalies_found": 12,
		"severity_distribution": map[string]any{
			"critical": 2,
			"warning":  5,
			"info":     5,
		},
		"analyzed_at": time.Now().UTC().Format(time.RFC3339),
	}

	_, err = client.ResumeIntent(ctx, intentID, result, axme.RequestOptions{})
	if err != nil {
		return fmt.Errorf("resume intent: %w", err)
	}
	fmt.Println("  Analysis complete. 12 anomalies (2 critical, 5 warning, 5 info)")
	fmt.Println("  Workflow forwards to summarizer agent on another machine.")
	return nil
}

func main() {
	apiKey := os.Getenv("AXME_API_KEY")
	if apiKey == "" {
		log.Fatal("Error: AXME_API_KEY not set.")
	}

	client, err := axme.NewClient(axme.ClientConfig{APIKey: apiKey})
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	ctx := context.Background()

	fmt.Printf("Agent listening on %s...\n", agentAddress)
	fmt.Println("Waiting for intents (Ctrl+C to stop)")

	intents, errCh := client.Listen(ctx, agentAddress, axme.ListenOptions{})

	go func() {
		for err := range errCh {
			log.Printf("Listen error: %v", err)
		}
	}()

	for delivery := range intents {
		intentID, _ := delivery["intent_id"].(string)
		status, _ := delivery["status"].(string)

		if intentID == "" {
			continue
		}

		if status == "DELIVERED" || status == "CREATED" || status == "IN_PROGRESS" {
			fmt.Printf("[%s] Intent received: %s\n", status, intentID)
			if err := handleIntent(ctx, client, intentID); err != nil {
				fmt.Printf("  Error processing intent: %v\n", err)
			}
		}
	}
}
