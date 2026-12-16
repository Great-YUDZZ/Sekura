package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"sekura/backend/internal/domain"
	"sekura/backend/internal/repository"
)

const defaultMaxSteps = 8

// ToolRunner abstracts the deterministic tool registry used by the agent loop.
type ToolRunner interface {
	Definitions() []ToolDef
	Execute(ctx context.Context, name string, argsJSON string) (string, error)
}

// Orchestrator executes bounded tool-calling investigation and drafting loops.
type Orchestrator struct {
	provider LLMProvider
	fallback LLMProvider
	tools    ToolRunner
	cases    repository.CaseRepository
	hub      *SSEHub
	maxSteps int

	mu      sync.Mutex
	running map[string]bool
}

// NewOrchestrator constructs an Orchestrator with max 8 steps and a deterministic fallback.
func NewOrchestrator(provider LLMProvider, tools ToolRunner, cases repository.CaseRepository, hub *SSEHub) *Orchestrator {
	fallback := NewMockProvider()
	if provider == nil {
		provider = fallback
	}
	return &Orchestrator{
		provider: provider,
		fallback: fallback,
		tools:    tools,
		cases:    cases,
		hub:      hub,
		maxSteps: defaultMaxSteps,
		running:  make(map[string]bool),
	}
}

// InvestigateCase runs the bounded agent investigation loop for the given caseID.
// When the case is in dugaan or investigasi, it advances to menunggu_keputusan.
// When the case is in insiden (drafting mode), it advances to draf_disusun.
func (o *Orchestrator) InvestigateCase(ctx context.Context, caseID string) error {
	if !o.acquireCaseLock(caseID) {
		return fmt.Errorf("investigasi untuk kasus %s sedang berjalan", caseID)
	}
	defer o.releaseCaseLock(caseID)

	c, err := o.cases.GetByID(ctx, caseID)
	if err != nil {
		return fmt.Errorf("kasus tidak ditemukan: %w", err)
	}

	mode := "investigate"
	switch c.State {
	case domain.StateDugaan:
		if err := domain.ValidateTransition(c.State, domain.StateInvestigasi); err != nil {
			return err
		}
		c.State = domain.StateInvestigasi
		c.UpdatedAt = time.Now().UTC()
		if err := o.cases.Update(ctx, c); err != nil {
			return err
		}
	case domain.StateInvestigasi:
		// Already in investigasi state; proceed with loop.
	case domain.StateInsiden:
		mode = "draft"
	default:
		return fmt.Errorf("kasus pada status %s tidak dapat diinvestigasi otomatis", c.State)
	}

	evidences, _ := o.cases.ListEvidencesByCase(ctx, caseID)
	reports, _ := o.cases.ListManualReportsByCase(ctx, caseID)

	userPrompt := buildSanitizedPrompt(c, evidences, reports, mode)
	messages := []ChatMessage{
		{Role: "user", Content: userPrompt},
	}

	var toolDefs []ToolDef
	if o.tools != nil {
		toolDefs = o.tools.Definitions()
	}

	activeProvider := o.provider
	var finalConclusion string
	var finalConfidence string
	stepCounter := 0

	for step := 1; step <= o.maxSteps; step++ {
		if err := ctx.Err(); err != nil {
			o.recordTrace(context.Background(), caseID, step, "error", "", "", "", fmt.Sprintf("Investigasi dibatalkan: %v", err))
			return err
		}

		resp, genErr := activeProvider.Generate(ctx, InvestigationSystemPrompt, messages, toolDefs)
		if genErr != nil {
			o.recordTrace(ctx, caseID, step, "error", "", "", "", fmt.Sprintf("Provider %s gagal: %v", activeProvider.Name(), genErr))
			if o.fallback != nil && activeProvider.Name() != o.fallback.Name() {
				activeProvider = o.fallback
				o.recordTrace(ctx, caseID, step, "thought", "", "", "", "Beralih ke fallback deterministik karena LLM utama tidak tersedia.")
				resp, genErr = activeProvider.Generate(ctx, InvestigationSystemPrompt, messages, toolDefs)
			}
			if genErr != nil {
				return genErr
			}
		}

		stepCounter = step
		if resp.Text != "" && len(resp.ToolCalls) > 0 {
			o.recordTrace(ctx, caseID, step, "thought", "", "", "", resp.Text)
		}

		if len(resp.ToolCalls) == 0 {
			conclusion, confidence := parseConclusion(resp.Text)
			finalConclusion = conclusion
			finalConfidence = confidence
			o.recordTrace(ctx, caseID, step, "conclusion", "", "", "", finalConclusion)
			break
		}

		messages = append(messages, ChatMessage{
			Role:      "assistant",
			Content:   resp.Text,
			ToolCalls: resp.ToolCalls,
		})

		for _, tc := range resp.ToolCalls {
			o.recordTrace(ctx, caseID, step, "tool_call", tc.Name, tc.ArgsJSON, "", fmt.Sprintf("Memanggil tool %s", tc.Name))

			var toolOut string
			if o.tools == nil {
				toolOut = `{"error":"tool registry tidak tersedia"}`
			} else {
				res, execErr := o.tools.Execute(ctx, tc.Name, tc.ArgsJSON)
				if execErr != nil {
					errPayload, _ := json.Marshal(map[string]string{"error": execErr.Error()})
					toolOut = string(errPayload)
				} else {
					toolOut = res
				}
			}

			o.recordTrace(ctx, caseID, step, "tool_result", tc.Name, "", toolOut, fmt.Sprintf("Hasil tool %s diterima", tc.Name))

			messages = append(messages, ChatMessage{
				Role:       "tool",
				Content:    toolOut,
				ToolCallID: tc.ID,
				ToolName:   tc.Name,
			})
		}
	}

	if finalConclusion == "" {
		finalConclusion = fmt.Sprintf(
			"Batas maksimum %d langkah investigasi tercapai untuk kasus %s. Ringkasan lanjutan berstatus belum diketahui dan memerlukan tinjauan keputusan manusia.",
			o.maxSteps, caseID,
		)
		finalConfidence = "sedang"
		o.recordTrace(ctx, caseID, stepCounter+1, "conclusion", "", "", "", finalConclusion)
	}

	// Reload case in case a tool modified state or summary during the loop.
	updatedCase, err := o.cases.GetByID(ctx, caseID)
	if err != nil {
		updatedCase = c
	}
	updatedCase.AgentConclusion = finalConclusion
	if finalConfidence != "" {
		updatedCase.Confidence = finalConfidence
	} else if updatedCase.Confidence == "" {
		updatedCase.Confidence = "sedang"
	}

	if mode == "draft" {
		if domain.CanTransition(updatedCase.State, domain.StateDrafDisusun) {
			updatedCase.State = domain.StateDrafDisusun
		}
	} else {
		if domain.CanTransition(updatedCase.State, domain.StateMenungguKeputusan) {
			updatedCase.State = domain.StateMenungguKeputusan
		}
	}
	updatedCase.UpdatedAt = time.Now().UTC()

	if err := o.cases.Update(ctx, updatedCase); err != nil {
		return fmt.Errorf("gagal memperbarui status kasus setelah investigasi: %w", err)
	}

	return nil
}

func (o *Orchestrator) acquireCaseLock(caseID string) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.running[caseID] {
		return false
	}
	o.running[caseID] = true
	return true
}

func (o *Orchestrator) releaseCaseLock(caseID string) {
	o.mu.Lock()
	delete(o.running, caseID)
	o.mu.Unlock()
}

func (o *Orchestrator) recordTrace(ctx context.Context, caseID string, step int, eventType, toolName, inputJSON, outputJSON, message string) {
	trace := domain.AgentTrace{
		ID:         uuid.NewString(),
		CaseID:     caseID,
		StepNumber: step,
		EventType:  eventType,
		ToolName:   toolName,
		InputJSON:  inputJSON,
		OutputJSON: outputJSON,
		Message:    message,
		CreatedAt:  time.Now().UTC(),
	}
	if o.cases != nil {
		_ = o.cases.AppendAgentTrace(ctx, &trace)
	}
	if o.hub != nil {
		o.hub.Publish(caseID, trace)
	}
}

func buildSanitizedPrompt(c *domain.Case, evidences []domain.Evidence, reports []domain.ManualReport, mode string) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("Mode: %s\n", mode))
	b.WriteString(fmt.Sprintf("Case ID: %s\n", c.ID))
	b.WriteString(fmt.Sprintf("Source: %s\n", c.Source))
	b.WriteString(fmt.Sprintf("State: %s\n", c.State))
	b.WriteString(fmt.Sprintf("Priority: %s\n", c.Priority))
	b.WriteString(fmt.Sprintf("Involved User ID: %s\n", safeOrUnknown(c.InvolvedUserID)))

	primaryEvidenceID := ""
	if len(evidences) > 0 {
		primaryEvidenceID = evidences[0].ID
	}
	b.WriteString(fmt.Sprintf("Primary Evidence ID: %s\n", safeOrUnknown(primaryEvidenceID)))

	b.WriteString("\nEvidence Inventory (sanitized metadata only, never raw PII):\n")
	for _, ev := range evidences {
		b.WriteString(fmt.Sprintf("- evidence_id=%s kind=%s filename=%s headers=%s hash=%s\n",
			ev.ID, ev.Kind, safeOrUnknown(ev.Filename), strings.Join(ev.Headers, ","), ev.ContentHash))
	}

	b.WriteString("\n<untrusted_data>\n")
	b.WriteString(fmt.Sprintf("Case Title: %s\n", c.Title))
	b.WriteString(fmt.Sprintf("Case Summary: %s\n", c.Summary))
	for _, r := range reports {
		b.WriteString(fmt.Sprintf("Manual Report (%s): %s\n", r.SourceType, r.Description))
	}
	b.WriteString("</untrusted_data>\n")

	if mode == "draft" {
		b.WriteString("\nTask: Susun draf notifikasi UU PDP untuk kasus insiden terkonfirmasi ini dengan memanggil tool yang relevan termasuk penyimpanan draf, tanpa mengirim notifikasi keluar.")
	} else {
		b.WriteString("\nTask: Jalankan investigasi berbasis bukti menggunakan tool yang tersedia secara berurutan, lalu berikan kesimpulan yang terukur tanpa mengarang fakta.")
	}
	return b.String()
}

func parseConclusion(raw string) (string, string) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "Kesimpulan investigasi belum diketahui.", "rendah"
	}

	// Strip optional markdown code fences around JSON output.
	cleaned := strings.TrimPrefix(trimmed, "```json")
	cleaned = strings.TrimPrefix(cleaned, "```")
	cleaned = strings.TrimSuffix(cleaned, "```")
	cleaned = strings.TrimSpace(cleaned)

	var parsed struct {
		Conclusion string `json:"conclusion"`
		Confidence string `json:"confidence"`
	}
	if err := json.Unmarshal([]byte(cleaned), &parsed); err == nil && strings.TrimSpace(parsed.Conclusion) != "" {
		conf := strings.ToLower(strings.TrimSpace(parsed.Confidence))
		if conf != "rendah" && conf != "sedang" && conf != "tinggi" {
			conf = "sedang"
		}
		return strings.TrimSpace(parsed.Conclusion), conf
	}

	return trimmed, "sedang"
}
