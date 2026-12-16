package domain

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidTransition   = errors.New("transisi status kasus tidak valid")
	ErrUnauthorizedRole    = errors.New("role tidak memiliki wewenang approval")
	ErrSeparationOfDuties  = errors.New("pelanggaran separation of duties: pelaku yang terlibat tidak dapat memutuskan atau menyetujui kasusnya sendiri")
	ErrMissingActor        = errors.New("actor_id wajib diisi")
)

// allowedTransitions defines the strict directed graph of Sekura case states.
var allowedTransitions = map[CaseState]map[CaseState]bool{
	StateDugaan: {
		StateInvestigasi: true,
	},
	StateInvestigasi: {
		StateMenungguKeputusan: true,
	},
	StateMenungguKeputusan: {
		StateSah:         true,
		StateNyarisBocor: true,
		StateInsiden:     true,
		StateInvestigasi: true,
	},
	StateSah:         {},
	StateNyarisBocor: {},
	StateInsiden: {
		StateDrafDisusun: true,
	},
	StateDrafDisusun: {
		StateMenungguApproval: true,
	},
	StateMenungguApproval: {
		StateDisetujui:   true,
		StateDrafDisusun: true,
	},
	StateDisetujui: {
		StateTerkirim:   true,
		StateGagalKirim: true,
	},
	StateTerkirim: {},
	StateGagalKirim: {
		StateTerkirim:    true,
		StateDrafDisusun: true,
	},
}

// CanTransition returns true if moving from 'from' to 'to' is permitted by the Sekura state machine.
func CanTransition(from, to CaseState) bool {
	if from == to {
		return false
	}
	targets, ok := allowedTransitions[from]
	if !ok {
		return false
	}
	return targets[to]
}

// ValidateTransition returns nil if the transition from 'from' to 'to' is valid, or an error otherwise.
func ValidateTransition(from, to CaseState) error {
	if !CanTransition(from, to) {
		return fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, from, to)
	}
	return nil
}

// IsApproverRole reports whether the given role has decision/approval authority (CTO or Backup Approver).
func IsApproverRole(role UserRole) bool {
	return role == RoleCTO || role == RoleBackupApprover
}

// CheckSeparationOfDuties enforces that only an authorized approver who is not the involved user may decide or approve.
func CheckSeparationOfDuties(actorID string, actorRole UserRole, involvedUserID string) error {
	if actorID == "" {
		return ErrMissingActor
	}
	if !IsApproverRole(actorRole) {
		return fmt.Errorf("%w: role %s", ErrUnauthorizedRole, actorRole)
	}
	if involvedUserID != "" && actorID == involvedUserID {
		return fmt.Errorf("%w: actor %s terlibat pada kasus", ErrSeparationOfDuties, actorID)
	}
	return nil
}
