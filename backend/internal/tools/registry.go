package tools

import (
	"context"
	"fmt"
	"strings"

	"sekura/backend/internal/repository"
	"sekura/backend/internal/security"
)

// ToolDefinition mendeskripsikan metadata dan JSON schema untuk 5 tool deterministik Sekura.
type ToolDefinition struct {
	Name             string         `json:"name"`
	Description      string         `json:"description"`
	ParametersSchema map[string]any `json:"parameters_schema"`
}

// Registry mengelola eksekusi eksklusif 5 tool investigasi yang seluruh output-nya dimasking.
type Registry struct {
	stores *repository.Stores
}

// NewRegistry membuat Registry tool baru berbasis repository.Stores.
func NewRegistry(stores *repository.Stores) *Registry {
	return &Registry{stores: stores}
}

// Definitions mengembalikan daftar resmi 5 tool yang diizinkan untuk agent investigasi.
func (r *Registry) Definitions() []ToolDefinition {
	return []ToolDefinition{
		{
			Name:        "check_authorization",
			Description: "Memeriksa validitas ExportPermit secara deterministik: keberadaan permit, kedaluwarsa, pemakaian berulang, kecocokan tabel, kecocokan tujuan, batas baris, dan status break-glass.",
			ParametersSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"case_id": map[string]any{
						"type":        "string",
						"description": "ID kasus untuk memuat export request terbaru secara otomatis.",
					},
					"permit_id": map[string]any{
						"type":        "string",
						"description": "ID ExportPermit yang akan diverifikasi.",
					},
					"requested_table": map[string]any{
						"type":        "string",
						"description": "Nama tabel yang diminta untuk diekspor.",
					},
					"row_count": map[string]any{
						"type":        "integer",
						"description": "Jumlah baris data yang diminta untuk diekspor.",
					},
					"destination": map[string]any{
						"type":        "string",
						"description": "Tujuan ekspor yang diminta.",
					},
					"is_break_glass": map[string]any{
						"type":        "boolean",
						"description": "Apakah permintaan menggunakan prosedur darurat break-glass.",
					},
				},
			},
		},
		{
			Name:        "get_access_history",
			Description: "Mengambil riwayat log akses pengguna terkait di schema target_sim dan mendeteksi anomali seperti login gagal berulang atau IP asing.",
			ParametersSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"case_id": map[string]any{
						"type":        "string",
						"description": "ID kasus untuk menyelesaikan involved_user_id secara otomatis.",
					},
					"user_id": map[string]any{
						"type":        "string",
						"description": "ID pengguna yang riwayat aksesnya diperiksa.",
					},
					"hours_back": map[string]any{
						"type":        "integer",
						"description": "Rentang waktu ke belakang dalam jam (default 72, maks 720).",
					},
				},
			},
		},
		{
			Name:        "match_leaked_data",
			Description: "Mencocokkan evidence kebocoran data pada suatu kasus terhadap data nasabah sintetis target_sim secara deterministik tanpa mengembalikan PII mentah.",
			ParametersSchema: map[string]any{
				"type":     "object",
				"required": []string{"case_id"},
				"properties": map[string]any{
					"case_id": map[string]any{
						"type":        "string",
						"description": "ID kasus yang sedang diinvestigasi.",
					},
					"evidence_id": map[string]any{
						"type":        "string",
						"description": "ID evidence spesifik (opsional; default evidence leaked_file terbaru pada kasus).",
					},
				},
			},
		},
		{
			Name:        "count_affected_subjects",
			Description: "Menghitung secara deterministik jumlah subjek data unik yang terdampak pada kasus serta mengevaluasi kewajiban notifikasi UU PDP 72 jam.",
			ParametersSchema: map[string]any{
				"type":     "object",
				"required": []string{"case_id"},
				"properties": map[string]any{
					"case_id": map[string]any{
						"type":        "string",
						"description": "ID kasus yang jumlah subjek terdampaknya akan dihitung.",
					},
				},
			},
		},
		{
			Name:        "save_draft_notice",
			Description: "Menyimpan draf notifikasi insiden untuk regulator atau subjek data beserta content_hash SHA-256 dan referensi bukti.",
			ParametersSchema: map[string]any{
				"type":     "object",
				"required": []string{"case_id", "recipient_type", "recipient_addr", "subject", "body_markdown"},
				"properties": map[string]any{
					"case_id": map[string]any{
						"type":        "string",
						"description": "ID kasus terkait.",
					},
					"recipient_type": map[string]any{
						"type":        "string",
						"enum":        []string{"regulator", "subject"},
						"description": "Jenis penerima notifikasi: regulator atau subject.",
					},
					"recipient_addr": map[string]any{
						"type":        "string",
						"description": "Alamat atau kanal tujuan penerima notifikasi.",
					},
					"subject": map[string]any{
						"type":        "string",
						"description": "Judul atau subjek notifikasi.",
					},
					"body_markdown": map[string]any{
						"type":        "string",
						"description": "Isi draf notifikasi dalam format Markdown tanpa PII mentah.",
					},
					"evidence_refs": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string"},
						"description": "Daftar ID evidence atau match result yang dirujuk.",
					},
					"created_by": map[string]any{
						"type":        "string",
						"description": "ID pengguna pembuat draf (opsional).",
					},
				},
			},
		},
	}
}

// Execute menjalankan salah satu dari 5 tool deterministik dan selalu melewati MaskAndValidateJSON.
func (r *Registry) Execute(ctx context.Context, name string, argsJSON string) (string, error) {
	if r == nil || r.stores == nil {
		return "", fmt.Errorf("tool registry stores not initialized")
	}

	rawArgs := strings.TrimSpace(argsJSON)
	if rawArgs == "" {
		rawArgs = "{}"
	}

	var (
		out any
		err error
	)

	switch strings.TrimSpace(name) {
	case "check_authorization":
		out, err = r.executeCheckAuthorization(ctx, rawArgs)
	case "get_access_history":
		out, err = r.executeGetAccessHistory(ctx, rawArgs)
	case "match_leaked_data":
		out, err = r.executeMatchLeakedData(ctx, rawArgs)
	case "count_affected_subjects":
		out, err = r.executeCountAffectedSubjects(ctx, rawArgs)
	case "save_draft_notice":
		out, err = r.executeSaveDraftNotice(ctx, rawArgs)
	default:
		return "", fmt.Errorf("unknown tool: %s", name)
	}
	if err != nil {
		return "", err
	}

	canaryNames, err := r.stores.Sim.ListCanaryNames(ctx, 300)
	if err != nil {
		return "", fmt.Errorf("load canary names: %w", err)
	}

	masked, err := security.MaskAndValidateJSON(out, canaryNames)
	if err != nil {
		return "", fmt.Errorf("mask and validate output for %s: %w", name, err)
	}
	return masked, nil
}
