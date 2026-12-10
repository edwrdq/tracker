package ship24

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

// reutrns client with sensible defaults
func NewClient(apiKey string) *Client {
	// set the baseURL , give httpclient a timeout until new requests
	return &Client{
		apiKey:     apiKey,
		baseURL:    "https://api.ship24.com/public/v1",
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// do sends a req with auth headers and returns the raw body
func (c *Client) do(ctx context.Context, method, path string, body any) ([]byte, error) {
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("ship24: encoding request: %w", err)
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return nil, fmt.Errorf("ship24: building request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer	"+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ship24: sending request: %w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("ship24: reading response: %w", err)
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("ship24: %s: %s", resp.Status, data)
	}
	return data, nil
}
