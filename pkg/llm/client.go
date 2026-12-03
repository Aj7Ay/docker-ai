package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"syscall"
	"time"
)

// Client sends chat requests. Timeouts come from each Endpoint.
type Client struct{ HTTP *http.Client }

// NewClient returns a client with no global timeout; Endpoint.Timeout applies per call.
func NewClient() *Client { return &Client{HTTP: &http.Client{}} }

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

// Complete returns the answer with markdown fences removed (for commands).
func (c *Client) Complete(ctx context.Context, ep Endpoint, system, user string) (string, error) {
	out, err := c.Chat(ctx, ep, system, user)
	if err != nil {
		return "", err
	}
	return CleanResponse(out), nil
}

// Chat sends one chat request and returns the raw answer text (for explanations).
func (c *Client) Chat(ctx context.Context, ep Endpoint, system, user string) (string, error) {
	if ep.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, ep.Timeout)
		defer cancel()
	}
	payload, err := json.Marshal(map[string]any{
		"model": ep.Model,
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": user},
		},
		"temperature": 0.1,
		"max_tokens":  1024,
		"stream":      false,
	})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ep.URL, bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if ep.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+ep.APIKey)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		if ep.Local && errors.Is(err, syscall.ECONNREFUSED) {
			return "", fmt.Errorf("no model server at %s: start Ollama with `ollama serve` (or the Ollama app) and try again", baseOf(ep.URL))
		}
		return "", fmt.Errorf("LLM request failed: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		if ep.Local && resp.StatusCode == http.StatusNotFound && strings.Contains(string(body), "not found") {
			return "", fmt.Errorf("model %q is not installed: run `ollama pull %s`", ep.Model, ep.Model)
		}
		return "", fmt.Errorf("LLM API returned %d: %s", resp.StatusCode, body)
	}
	var cr chatResponse
	if err := json.Unmarshal(body, &cr); err != nil {
		return "", fmt.Errorf("LLM API returned invalid JSON: %w", err)
	}
	if len(cr.Choices) == 0 {
		return "", errors.New("no response from LLM")
	}
	return strings.TrimSpace(cr.Choices[0].Message.Content), nil
}

// Ping checks quickly that the server answers (GET <base>/models).
func (c *Client) Ping(ctx context.Context, ep Endpoint) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseOf(ep.URL)+"/models", nil)
	if err != nil {
		return err
	}
	if ep.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+ep.APIKey)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("model server returned %d", resp.StatusCode)
	}
	return nil
}

func baseOf(chatURL string) string { return strings.TrimSuffix(chatURL, "/chat/completions") }
