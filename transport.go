package observely

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

var endpoint = "http://localhost:8081/events"
var appName = "my-go-app" // opcional: parametrizable

func sendToServer(stream, line string, matchedRule Rule) {
	event := Event{
		RuleID:    matchedRule.ID,
		Message:   line,
		Stream:    stream,
		Timestamp: time.Now().Unix(),
		AppName:   appName,
	}
	body, _ := json.Marshal(event)
	resp, err := http.Post(endpoint, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Printf("observely: error sending event: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted {
		log.Printf("observely: error sending event: %v", resp.Status)
	}
}
