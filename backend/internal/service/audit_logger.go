package service

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/google/uuid"

	"sekura/backend/internal/domain"
	"sekura/backend/internal/repository"
	"sekura/backend/internal/security"
)

// AuditLogger appends hash-chained audit events in a thread-safe manner.
type AuditLogger struct {
	mu   sync.Mutex
	repo repository.AuditRepository
}

// NewAuditLogger creates an AuditLogger backed by AuditRepository.
func NewAuditLogger(repo repository.AuditRepository) *AuditLogger {
	return &AuditLogger{repo: repo}
}

// Log serializes payload, chains it to the previous event hash, and stores it.
func (l *AuditLogger) Log(ctx context.Context, caseID *string, actorID, actorRole, action string, payload any) error {
	if l == nil || l.repo == nil {
		return nil
	}

	payloadJSON := "{}"
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		payloadJSON = string(b)
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	prevHash, err := l.repo.GetLastHash(ctx)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	eventHash := security.ComputeAuditEventHash(prevHash, caseID, actorID, actorRole, action, payloadJSON, now)

	ev := &domain.AuditEvent{
		ID:          uuid.NewString(),
		CaseID:      caseID,
		ActorID:     actorID,
		ActorRole:   actorRole,
		Action:      action,
		PayloadJSON: payloadJSON,
		PrevHash:    prevHash,
		EventHash:   eventHash,
		CreatedAt:   now,
	}
	return l.repo.Append(ctx, ev)
}

// List returns audit events optionally filtered by caseID.
func (l *AuditLogger) List(ctx context.Context, caseID *string) ([]domain.AuditEvent, error) {
	return l.repo.List(ctx, caseID)
}

// VerifyChain validates the cryptographic hash chain of all stored audit events.
func (l *AuditLogger) VerifyChain(ctx context.Context) (bool, int, string, int, error) {
	events, err := l.repo.List(ctx, nil)
	if err != nil {
		return false, -1, "", 0, err
	}
	valid, brokenIdx, reason := security.VerifyAuditChain(events)
	return valid, brokenIdx, reason, len(events), nil
}
