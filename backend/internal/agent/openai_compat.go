package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// OpenAICompatProvider mendukung endpoint OpenAI-compatible seperti Ollama, vLLM, atau OpenRouter.
type OpenAICompatProvider struct {
	baseURL string
	apiKey  string
	model   string
	client  *http.Client
}

// NewOpenAICompatProvider membuat provider LLM OpenAI-compatible.
func NewOpenAICompatProvider(baseURL, apiKey, model string) (*OpenAICompatProvider, error) {
	cleanBase := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if cleanBase == "" {
		return nil, errors.New("ai_base_url wajib diisi untuk provider openai_compat")
	}
	cleanModel := strings.TrimSpace(model)
	if cleanModel == "" {
		cleanModel = "llama3.1"
	}
	return &OpenAICompatProvider{
		baseURL: cleanBase,
		apiKey:  strings.TrimSpace(apiKey),
		model:   cleanModel,
		client:  &http.Client{Timeout: 45 * time.Second},
	}, nil
}

func (p *OpenAICompatProvider) Name() string {
	return "openai-compat:" + p.model
}

func (p *OpenAICompatProvider) Generate(ctx context.Context, systemPrompt string, messages []ChatMessage, tools []ToolDef) (*LLMResponse, error) {
	oaiMsgs := make([]map[string]any, 0, len(messages)+1)
	if strings.TrimSpace(systemPrompt) != "" {
		oaiMsgs = append(oaiMsgs, map[string]any{
			"role":    "system",
			"content": systemPrompt,
		})
	}
	for _, m := range messages {
		switch m.Role {
		case "tool":
			oaiMsgs = append(oaiMsgs, map[string]any{
				"role":         "tool",
				"tool_call_id": m.ToolCallID,
				"name":         m.ToolName,
				"content":      m.Content,
			})
		case "assistant":
			entry := map[string]any{
				"role":    "assistant",
				"content": m.Content,
			}
			if len(m.ToolCalls) > 0 {
				tcs := make([]map[string]any, 0, len(m.ToolCalls))
				for _, tc := range m.ToolCalls {
					tcs = append(tcs, map[string]any{
						"id":   tc.ID,
						"type": "function",
						"function": map[string]any{
							"name":      tc.Name,
							"arguments": tc.ArgsJSON,
						},
					})
				}
				entry["tool_calls"] = tcs
			}
			oaiMsgs = append(oaiMsgs, entry)
		default:
			oaiMsgs = append(oaiMsgs, map[string]any{
				"role":    "user",
				"content": m.Content,
			})
		}
	}

	payload := map[string]any{
		"model":       p.model,
		"messages":    oaiMsgs,
		"temperature": 0.1,
	}
	if len(tools) > 0 {
		oaiTools := make([]map[string]any, 0, len(tools))
		for _, td := range tools {
			oaiTools = append(oaiTools, map[string]any{
				"type": "function",
				"function": map[string]any{
					"name":        td.Name,
					"description": td.Description,
					"parameters":  td.Parameters,
				},
			})
		}
		payload["tools"] = oaiTools
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	endpoint := p.baseURL + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if p.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+p.apiKey)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gagal menghubungi endpoint LLM: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("endpoint LLM mengembalikan status %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content   string `json:"content"`
				ToolCalls []struct {
					ID       string `json:"id"`
					Function struct {
						Name      string `json:"name"`
						Arguments string `json:"arguments"`
					} `json:"function"`
				} `json:"tool_calls"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return nil, fmt.Errorf("gagal parsing respons LLM: %w", err)
	}
	if len(parsed.Choices) == 0 {
		return nil, errors.New("respons LLM kosong")
	}

	choice := parsed.Choices[0].Message
	out := &LLMResponse{
		Text: choice.Content,
	}
	for _, tc := range choice.ToolCalls {
		out.ToolCalls = append(out.ToolCalls, ToolCall{
			ID:       tc.ID,
			Name:     tc.Function.Name,
			ArgsJSON: tc.Function.Arguments,
		})
	}
	return out, nil
}
