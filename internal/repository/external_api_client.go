package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

type ExternalAPIClient interface {
	SendMessage(ctx context.Context, endpoint string, message string) error
}

type externalAPIClient struct {
	httpClient *http.Client
}

func NewExternalAPIClient() ExternalAPIClient {
	return &externalAPIClient{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *externalAPIClient) SendMessage(ctx context.Context, endpoint string, message string) error {
	payload := map[string]string{
		"message": message,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	log.Printf("[External API Client] Sending message to %s: %s", endpoint, message)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 400 {
		return fmt.Errorf("external API returned error status %d: %s", resp.StatusCode, string(body))
	}

	log.Printf("[External API Client] Response from %s: status=%d, body=%s", endpoint, resp.StatusCode, string(body))
	return nil
}
