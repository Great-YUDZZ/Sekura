package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// ToolDef describes a callable tool exposed to an LLM provider.
type ToolDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

// ToolCall represents a single tool invocation requested by the LLM.
type ToolCall struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	ArgsJSON string `json:"args_json"`
}

// ChatMessage represents a message in the agent conversation history.
type ChatMessage struct {
	Role       string     `json:"role"` // user, assistant, tool
	Content    string     `json:"content"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	ToolName   string     `json:"tool_name,omitempty"`
}

// LLMResponse is the normalized output from an LLMProvider call.
type LLMResponse struct {
	Text      string     `json:"text"`
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
}

// LLMProvider abstracts LLM inference for investigation and drafting.
type LLMProvider interface {
	Name() string
	Generate(ctx context.Context, systemPrompt string, messages []ChatMessage, tools []ToolDef) (*LLMResponse, error)
}

// MockProvider provides deterministic responses when GEMINI_API_KEY is not set
// or during automated tests.
type MockProvider struct{}

// NewMockProvider creates a deterministic mock LLM provider.
func NewMockProvider() *MockProvider {
	return &MockProvider{}
}

func (m *MockProvider) Name() string {
	return "mock-deterministic"
}

func (m *MockProvider) Generate(ctx context.Context, systemPrompt string, messages []ChatMessage, tools []ToolDef) (*LLMResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	called := make(map[string]bool)
	var toolOutputs []string
	var initialPrompt string
	for _, msg := range messages {
		if msg.Role == "user" && initialPrompt == "" {
			initialPrompt = msg.Content
		}
		if msg.Role == "tool" && msg.ToolName != "" {
			called[msg.ToolName] = true
			toolOutputs = append(toolOutputs, msg.Content)
		}
		for _, tc := range msg.ToolCalls {
			called[tc.Name] = true
		}
	}

	caseID := extractField(initialPrompt, "Case ID:")
	evidenceID := extractField(initialPrompt, "Primary Evidence ID:")
	userID := extractField(initialPrompt, "Involved User ID:")
	mode := extractField(initialPrompt, "Mode:")

	isDraftMode := strings.EqualFold(mode, "draft")

	// Pick the next uncalled tool in logical order based on available ToolDefs.
	for _, td := range tools {
		if called[td.Name] {
			continue
		}
		lowerName := strings.ToLower(td.Name)
		isDraftTool := strings.Contains(lowerName, "draft") || strings.Contains(lowerName, "notice")

		// In investigation mode, skip draft creation unless explicitly requested.
		if !isDraftMode && isDraftTool {
			continue
		}

		args := buildDeterministicArgs(td, caseID, evidenceID, userID, toolOutputs)
		argsBytes, _ := json.Marshal(args)
		return &LLMResponse{
			Text: fmt.Sprintf("Memeriksa langkah investigasi menggunakan tool %s secara terstruktur.", td.Name),
			ToolCalls: []ToolCall{
				{
					ID:       fmt.Sprintf("mock-call-%d", len(called)+1),
					Name:     td.Name,
					ArgsJSON: string(argsBytes),
				},
			},
		}, nil
	}

	// All applicable tools have been executed; return deterministic synthesis.
	if isDraftMode {
		return &LLMResponse{
			Text: fmt.Sprintf(`{"conclusion":"Draf notifikasi UU PDP telah disusun berdasarkan bukti terverifikasi untuk kasus %s. Fakta yang belum terkonfirmasi tetap ditandai sebagai belum diketahui.","confidence":"tinggi"}`, safeOrUnknown(caseID)),
		}, nil
	}

	matchSummary := summarizeToolOutputs(toolOutputs)
	conclusion := fmt.Sprintf(
		"Investigasi otomatis selesai untuk kasus %s. %s Status dilanjutkan ke menunggu keputusan manusia (HITL). Fakta lain di luar bukti tercatat berstatus belum diketahui.",
		safeOrUnknown(caseID),
		matchSummary,
	)
	payload, _ := json.Marshal(map[string]string{
		"conclusion": conclusion,
		"confidence": "tinggi",
	})
	return &LLMResponse{
		Text: string(payload),
	}, nil
}

func buildDeterministicArgs(td ToolDef, caseID, evidenceID, userID string, toolOutputs []string) map[string]any {
	args := make(map[string]any)
	props, _ := td.Parameters["properties"].(map[string]any)
	if props == nil {
		return args
	}

	extractedMatchID := extractJSONStringFromOutputs(toolOutputs, "match_result_id", "id")

	for key := range props {
		lk := strings.ToLower(key)
		switch {
		case lk == "case_id":
			if caseID != "" {
				args[key] = caseID
			}
		case lk == "evidence_id":
			if evidenceID != "" {
				args[key] = evidenceID
			}
		case lk == "user_id" || lk == "involved_user_id":
			if userID != "" {
				args[key] = userID
			}
		case lk == "match_result_id":
			if extractedMatchID != "" {
				args[key] = extractedMatchID
			}
		case lk == "evidence_refs":
			if evidenceID != "" {
				args[key] = []string{evidenceID}
			}
		case lk == "recipient_type":
			args[key] = "regulator"
		case lk == "recipient_addr":
			args[key] = "pengawasan@komdigi.go.id"
		case lk == "subject":
			args[key] = fmt.Sprintf("Pemberitahuan Awal Dugaan Insiden Pelindungan Data Pribadi (%s)", safeOrUnknown(caseID))
		case lk == "body_markdown":
			args[key] = fmt.Sprintf(
				"## Pemberitahuan Insiden Data Pribadi\n\n"+
					"- ID Kasus: %s\n"+
					"- Ringkasan Awal: Terdeteksi indikasi paparan data yang memerlukan tinjauan dan konfirmasi penanggung jawab.\n"+
					"- Jumlah Subjek Terdampak Pasti: belum diketahui (menunggu verifikasi final).\n"+
					"- Langkah Penanganan: Isolasi akses, audit log terkait, dan evaluasi kewajiban notifikasi 3x24 jam sesuai UU PDP.",
				safeOrUnknown(caseID),
			)
		case lk == "hours" || lk == "lookback_hours" || lk == "hours_back":
			args[key] = 72
		}
	}
	return args
}

func extractField(text, prefix string) string {
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, prefix) {
			val := strings.TrimSpace(strings.TrimPrefix(trimmed, prefix))
			if val == "" || strings.EqualFold(val, "belum diketahui") || strings.EqualFold(val, "none") {
				return ""
			}
			return val
		}
	}
	return ""
}

func extractJSONStringFromOutputs(outputs []string, keys ...string) string {
	for i := len(outputs) - 1; i >= 0; i-- {
		var m map[string]any
		if err := json.Unmarshal([]byte(outputs[i]), &m); err != nil {
			continue
		}
		for _, k := range keys {
			if v, ok := m[k].(string); ok && v != "" {
				return v
			}
		}
	}
	return ""
}

func summarizeToolOutputs(outputs []string) string {
	if len(outputs) == 0 {
		return "Belum ada hasil tool tambahan; detail dampak berstatus belum diketahui."
	}
	return fmt.Sprintf("Sebanyak %d langkah pemeriksaan tool deterministik telah dijalankan dan hasilnya telah dicatat pada jejak audit kasus.", len(outputs))
}

func safeOrUnknown(val string) string {
	if strings.TrimSpace(val) == "" {
		return "belum diketahui"
	}
	return val
}
