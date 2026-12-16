package security

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"sekura/backend/internal/domain"
)

// SHA256Hex computes the lowercase hexadecimal SHA-256 digest of data.
func SHA256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// ComputeDraftHash computes a deterministic SHA-256 hash over the immutable contents of a notice draft.
func ComputeDraftHash(recipientType, recipientAddr, subject, bodyMarkdown string) string {
	canonical := fmt.Sprintf(
		"%d:%s\n%d:%s\n%d:%s\n%d:%s",
		len(recipientType), recipientType,
		len(recipientAddr), recipientAddr,
		len(subject), subject,
		len(bodyMarkdown), bodyMarkdown,
	)
	return SHA256Hex([]byte(canonical))
}

// ComputeAuditEventHash computes the chained SHA-256 hash for an audit_events record.
func ComputeAuditEventHash(
	prevHash string,
	caseID *string,
	actorID, actorRole, action, payloadJSON string,
	createdAt time.Time,
) string {
	caseTag := "0:"
	if caseID != nil {
		caseTag = fmt.Sprintf("1:%d:%s", len(*caseID), *caseID)
	}
	ts := createdAt.UTC().Format(time.RFC3339Nano)
	canonical := fmt.Sprintf(
		"%d:%s\n%s\n%d:%s\n%d:%s\n%d:%s\n%d:%s\n%d:%s",
		len(prevHash), prevHash,
		caseTag,
		len(actorID), actorID,
		len(actorRole), actorRole,
		len(action), action,
		len(payloadJSON), payloadJSON,
		len(ts), ts,
	)
	return SHA256Hex([]byte(canonical))
}

// VerifyAuditChain validates the hash chain integrity across an ordered slice of audit events.
// It returns (true, -1, "") when valid, or (false, index, reason) at the first tampered or broken link.
func VerifyAuditChain(events []domain.AuditEvent) (bool, int, string) {
	for i, ev := range events {
		if i > 0 {
			if ev.PrevHash != events[i-1].EventHash {
				return false, i, fmt.Sprintf("prev_hash mismatch at index %d", i)
			}
		}

		expected := ComputeAuditEventHash(
			ev.PrevHash,
			ev.CaseID,
			ev.ActorID,
			ev.ActorRole,
			ev.Action,
			ev.PayloadJSON,
			ev.CreatedAt,
		)
		if ev.EventHash == "" || ev.EventHash != expected {
			return false, i, fmt.Sprintf("event_hash mismatch at index %d", i)
		}
	}
	return true, -1, ""
}
