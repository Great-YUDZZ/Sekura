package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"google.golang.org/genai"
)

// GeminiProvider implements LLMProvider using Google's official GenAI Go SDK.
type GeminiProvider struct {
	client *genai.Client
	model  string
}

// NewGeminiProvider initializes a Gemini API provider. Returns an error if apiKey is empty.
func NewGeminiProvider(ctx context.Context, apiKey, model string) (*GeminiProvider, error) {
	key := strings.TrimSpace(apiKey)
	if key == "" {
		return nil, errors.New("GEMINI_API_KEY is empty: cannot initialize GeminiProvider")
	}
	chosenModel := strings.TrimSpace(model)
	if chosenModel == "" {
		chosenModel = "gemini-2.5-flash"
	}

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  key,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create genai client: %w", err)
	}

	return &GeminiProvider{
		client: client,
		model:  chosenModel,
	}, nil
}

func (g *GeminiProvider) Name() string {
	return "gemini:" + g.model
}

func (g *GeminiProvider) Generate(ctx context.Context, systemPrompt string, messages []ChatMessage, tools []ToolDef) (*LLMResponse, error) {
	if g == nil || g.client == nil {
		return nil, errors.New("GeminiProvider is not initialized (missing GEMINI_API_KEY)")
	}

	contents := buildGenaiContents(messages)
	var genaiTools []*genai.Tool
	if len(tools) > 0 {
		decls := make([]*genai.FunctionDeclaration, 0, len(tools))
		for _, td := range tools {
			decls = append(decls, &genai.FunctionDeclaration{
				Name:        td.Name,
				Description: td.Description,
				Parameters:  mapToGenaiSchema(td.Parameters),
			})
		}
		genaiTools = []*genai.Tool{{FunctionDeclarations: decls}}
	}

	cfg := &genai.GenerateContentConfig{
		Temperature: genai.Ptr[float32](0.1),
		Tools:       genaiTools,
	}
	if strings.TrimSpace(systemPrompt) != "" {
		cfg.SystemInstruction = genai.NewContentFromText(systemPrompt, genai.RoleUser)
	}

	resp, err := g.client.Models.GenerateContent(ctx, g.model, contents, cfg)
	if err != nil {
		return nil, fmt.Errorf("gemini GenerateContent failed: %w", err)
	}
	if resp == nil {
		return nil, errors.New("gemini returned empty response")
	}

	out := &LLMResponse{
		Text: strings.TrimSpace(resp.Text()),
	}
	for i, fc := range resp.FunctionCalls() {
		if fc == nil {
			continue
		}
		argsBytes, err := json.Marshal(fc.Args)
		if err != nil {
			argsBytes = []byte("{}")
		}
		callID := fc.ID
		if callID == "" {
			callID = fmt.Sprintf("gemini-call-%d", i+1)
		}
		out.ToolCalls = append(out.ToolCalls, ToolCall{
			ID:       callID,
			Name:     fc.Name,
			ArgsJSON: string(argsBytes),
		})
	}

	return out, nil
}

func buildGenaiContents(messages []ChatMessage) []*genai.Content {
	var contents []*genai.Content
	var pendingToolParts []*genai.Part

	flushToolParts := func() {
		if len(pendingToolParts) > 0 {
			contents = append(contents, genai.NewContentFromParts(pendingToolParts, genai.RoleUser))
			pendingToolParts = nil
		}
	}

	for _, msg := range messages {
		if msg.Role == "tool" {
			respMap := map[string]any{"output": msg.Content}
			var parsed map[string]any
			if err := json.Unmarshal([]byte(msg.Content), &parsed); err == nil && parsed != nil {
				respMap = parsed
			}
			pendingToolParts = append(pendingToolParts, genai.NewPartFromFunctionResponse(msg.ToolName, respMap))
			continue
		}

		flushToolParts()

		switch msg.Role {
		case "assistant":
			var parts []*genai.Part
			if strings.TrimSpace(msg.Content) != "" {
				parts = append(parts, genai.NewPartFromText(msg.Content))
			}
			for _, tc := range msg.ToolCalls {
				argsMap := make(map[string]any)
				if tc.ArgsJSON != "" {
					_ = json.Unmarshal([]byte(tc.ArgsJSON), &argsMap)
				}
				parts = append(parts, genai.NewPartFromFunctionCall(tc.Name, argsMap))
			}
			if len(parts) > 0 {
				contents = append(contents, genai.NewContentFromParts(parts, genai.RoleModel))
			}
		default:
			contents = append(contents, genai.NewContentFromText(msg.Content, genai.RoleUser))
		}
	}

	flushToolParts()
	return contents
}

func mapToGenaiSchema(m map[string]any) *genai.Schema {
	if len(m) == 0 {
		return nil
	}
	s := &genai.Schema{}

	if t, ok := m["type"].(string); ok {
		switch strings.ToUpper(t) {
		case "OBJECT":
			s.Type = genai.TypeObject
		case "STRING":
			s.Type = genai.TypeString
		case "INTEGER":
			s.Type = genai.TypeInteger
		case "NUMBER":
			s.Type = genai.TypeNumber
		case "BOOLEAN":
			s.Type = genai.TypeBoolean
		case "ARRAY":
			s.Type = genai.TypeArray
		}
	}
	if desc, ok := m["description"].(string); ok {
		s.Description = desc
	}
	if enumRaw, ok := m["enum"].([]string); ok {
		s.Enum = enumRaw
	} else if enumAny, ok := m["enum"].([]any); ok {
		for _, v := range enumAny {
			if str, ok := v.(string); ok {
				s.Enum = append(s.Enum, str)
			}
		}
	}
	if reqRaw, ok := m["required"].([]string); ok {
		s.Required = reqRaw
	} else if reqAny, ok := m["required"].([]any); ok {
		for _, v := range reqAny {
			if str, ok := v.(string); ok {
				s.Required = append(s.Required, str)
			}
		}
	}
	if props, ok := m["properties"].(map[string]any); ok {
		s.Properties = make(map[string]*genai.Schema, len(props))
		for k, v := range props {
			if sub, ok := v.(map[string]any); ok {
				s.Properties[k] = mapToGenaiSchema(sub)
			}
		}
	}
	if items, ok := m["items"].(map[string]any); ok {
		s.Items = mapToGenaiSchema(items)
	}

	return s
}
