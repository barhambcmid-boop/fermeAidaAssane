package firebase

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"ferme-aida-assane/backend/config"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

// Client appelle Firebase Data Connect via l'API REST.
type Client struct {
	http *http.Client
}

// NewClient crée un client authentifié via Application Default Credentials.
func NewClient(ctx context.Context) (*Client, error) {
	creds, err := google.FindDefaultCredentials(ctx,
		"https://www.googleapis.com/auth/cloud-platform",
	)
	if err != nil {
		return nil, fmt.Errorf("ADC: %w", err)
	}
	return &Client{
		http: oauth2.NewClient(ctx, creds.TokenSource),
	}, nil
}

// ExecuteQuery exécute une query Data Connect nommée.
func (c *Client) ExecuteQuery(ctx context.Context, operationName string, variables map[string]any) (json.RawMessage, error) {
	return c.call(ctx, "executeQuery", operationName, variables)
}

// ExecuteMutation exécute une mutation Data Connect nommée.
func (c *Client) ExecuteMutation(ctx context.Context, operationName string, variables map[string]any) (json.RawMessage, error) {
	return c.call(ctx, "executeMutation", operationName, variables)
}

// ── types internes ────────────────────────────────────────────────────────────

type dcRequest struct {
	OperationName string         `json:"operationName"`
	Variables     map[string]any `json:"variables,omitempty"`
}

type dcResponse struct {
	Data   json.RawMessage `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

func (c *Client) call(ctx context.Context, action, operationName string, variables map[string]any) (json.RawMessage, error) {
	url := fmt.Sprintf("%s:%s", config.BaseURL, action)

	body, _ := json.Marshal(dcRequest{OperationName: operationName, Variables: variables})

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http: %w", err)
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, raw)
	}

	var result dcResponse
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, err
	}
	if len(result.Errors) > 0 {
		return nil, fmt.Errorf("graphql: %s", result.Errors[0].Message)
	}
	return result.Data, nil
}
