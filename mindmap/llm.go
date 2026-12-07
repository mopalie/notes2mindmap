package mindmap

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	DefaultXAIBaseURL = "https://api.x.ai/v1"
	DefaultGrokModel  = "grok-3-mini"
)

// LLMConfig configures an OpenAI-compatible chat completions endpoint (defaults to xAI Grok API).
type LLMConfig struct {
	BaseURL string
	APIKey  string
	Model   string
	Client  *http.Client
}

type chatRequest struct {
	Model       string        `json:"model"`
	Temperature float64       `json:"temperature"`
	Messages    []chatMessage `json:"messages"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

const systemPrompt = `You organize messy team notes into a concise hierarchical mind map.
Return ONLY valid JSON matching this schema (no markdown fences, no commentary):
{"label":"Root Topic","children":[{"label":"Branch","children":[{"label":"Leaf"}]}]}
Rules:
- Keep node labels concise (under 12 words).
- Preserve the source language (Chinese or English).
- Group related points cleanly into 2 to 4 hierarchy levels.`

// SynthesizeWithLLM calls an xAI Grok or OpenAI-compatible Chat Completions API to build a mind map tree.
func SynthesizeWithLLM(ctx context.Context, cfg LLMConfig, notes string, titleHint string) (*Node, error) {
	if strings.TrimSpace(cfg.APIKey) == "" {
		return nil, fmt.Errorf("missing API key (set XAI_API_KEY, GROK_API_KEY, or OPENAI_API_KEY)")
	}
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = DefaultXAIBaseURL
	}
	model := strings.TrimSpace(cfg.Model)
	if model == "" {
		model = DefaultGrokModel
	}
	client := cfg.Client
	if client == nil {
		client = &http.Client{Timeout: 45 * time.Second}
	}

	userContent := notes
	if strings.TrimSpace(titleHint) != "" {
		userContent = fmt.Sprintf("Preferred root title: %s\n\nNotes:\n%s", strings.TrimSpace(titleHint), notes)
	}

	reqBody, err := json.Marshal(chatRequest{
		Model:       model,
		Temperature: 0.2,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userContent},
		},
	})
	if err != nil {
		return nil, err
	}

	endpoint := baseURL + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(reqBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+cfg.APIKey)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("llm request failed: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("read llm response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("llm api returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	var parsed chatResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("decode llm response: %w", err)
	}
	if parsed.Error != nil {
		return nil, fmt.Errorf("llm api error: %s", parsed.Error.Message)
	}
	if len(parsed.Choices) == 0 {
		return nil, fmt.Errorf("llm api returned no choices")
	}

	content := stripCodeFences(parsed.Choices[0].Message.Content)
	var root Node
	if err := json.Unmarshal([]byte(content), &root); err != nil {
		return nil, fmt.Errorf("invalid mindmap JSON from model: %w", err)
	}
	if strings.TrimSpace(root.Label) == "" {
		if strings.TrimSpace(titleHint) != "" {
			root.Label = strings.TrimSpace(titleHint)
		} else {
			root.Label = "Notes Mind Map"
		}
	}
	AssignIDs(&root)
	return &root, nil
}

func stripCodeFences(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		if idx := strings.Index(s, "\n"); idx != -1 {
			s = s[idx+1:]
		}
		if end := strings.LastIndex(s, "```"); end != -1 {
			s = s[:end]
		}
	}
	return strings.TrimSpace(s)
}
