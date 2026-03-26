// Multi-agent across machines - Go initiator.
//
// Submit a multi-step analysis intent. The analyzer agent processes it on
// one machine, then the summarizer agent picks it up on another machine.
// AXME handles durable delivery and recovery across machine boundaries.
//
// Usage:
//
//	export AXME_API_KEY="your-key"
//	go run main.go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/AxmeAI/axme-sdk-go/axme"
)

func main() {
	client, err := axme.NewClient(axme.ClientConfig{
		APIKey: os.Getenv("AXME_API_KEY"),
	})
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	ctx := context.Background()

	intentID, err := client.SendIntent(ctx, map[string]any{
		"intent_type":   "intent.analysis.multi_step.v1",
		"to_agent":      "agent://myorg/production/analyzer",
		"job_id":         "JOB-2026-0088",
		"dataset":        "server-logs-march",
		"analysis_type":  "anomaly_detection",
		"time_range":     "2026-03-01/2026-03-26",
	}, axme.RequestOptions{})
	if err != nil {
		log.Fatalf("send intent: %v", err)
	}
	fmt.Printf("Intent submitted: %s\n", intentID)

	result, err := client.WaitFor(ctx, intentID, axme.ObserveOptions{})
	if err != nil {
		log.Fatalf("wait: %v", err)
	}
	fmt.Printf("Final status: %v\n", result["status"])
}
