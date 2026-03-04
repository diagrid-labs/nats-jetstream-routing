package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/dapr/go-sdk/service/common"
	daprd "github.com/dapr/go-sdk/service/http"
)

var (
	logger = log.New(os.Stdout, "", 0)
)

func main() {
	// Create a new Dapr service on port 3000
	s := daprd.NewService(":3000")

	// Define the subscription
	sub := &common.Subscription{
		PubsubName: "jetstream-pubsub",
		Topic:      "orders.>", // Wildcard subscription
		Route:      "/process-order",
	}

	// Register the topic handler
	if err := s.AddTopicEventHandler(sub, eventHandler); err != nil {
		logger.Fatalf("error adding topic subscription: %v", err)
	}

	// Start the service
	logger.Println("Starting server on port 3000")
	if err := s.Start(); err != nil && err != http.ErrServerClosed {
		logger.Fatalf("error listening: %v", err)
	}
}

func eventHandler(ctx context.Context, e *common.TopicEvent) (retry bool, err error) {
	// Dapr populates e.Topic with the ACTUAL topic name, not the wildcard
	logger.Printf("[Processor] Received Event:")
	logger.Printf("  - Actual Topic: %s", e.Topic)
	logger.Printf("  - Message ID: %s", e.ID)

	// Check the data payload
	var data map[string]interface{}
	// Handle string or byte array data
	var dataBytes []byte
	switch v := e.Data.(type) {
	case string:
		dataBytes = []byte(v)
	case []byte:
		dataBytes = v
	default:
		dataBytes, _ = json.Marshal(v)
	}

	if err := json.Unmarshal(dataBytes, &data); err != nil {
		logger.Printf("  - Data (raw): %v", e.Data)
	} else {
		// Log JSON data for verification
		jsonData, _ := json.Marshal(data)
		logger.Printf("  - Data (json): %s", string(jsonData))
	}

	// Routing logic
	switch e.Topic {
	case "orders.created":
		logger.Println("  => ACTION: Creating order...")
	case "orders.cancelled":
		logger.Println("  => ACTION: Cancelling order...")
	default:
		logger.Printf("  => ACTION: Unknown topic '%s', logging only.", e.Topic)
	}

	return false, nil
}
