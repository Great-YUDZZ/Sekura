package domain

import (
	"errors"
	"testing"
)

func TestStateTransitionsMatrix(t *testing.T) {
	allStates := []CaseState{
		StateDugaan,
		StateInvestigasi,
		StateMenungguKeputusan,
		StateSah,
		StateNyarisBocor,
		StateInsiden,
		StateDrafDisusun,
		StateMenungguApproval,
		StateDisetujui,
		StateTerkirim,
		StateGagalKirim,
	}

	validPairs := map[[2]CaseState]bool{
		{StateDugaan, StateInvestigasi}:                 true,
		{StateInvestigasi, StateMenungguKeputusan}:      true,
		{StateMenungguKeputusan, StateSah}:              true,
		{StateMenungguKeputusan, StateNyarisBocor}:      true,
		{StateMenungguKeputusan, StateInsiden}:          true,
		{StateMenungguKeputusan, StateInvestigasi}:      true,
		{StateInsiden, StateDrafDisusun}:                true,
		{StateDrafDisusun, StateMenungguApproval}:       true,
		{StateMenungguApproval, StateDisetujui}:         true,
		{StateMenungguApproval, StateDrafDisusun}:       true,
		{StateDisetujui, StateTerkirim}:                 true,
		{StateDisetujui, StateGagalKirim}:               true,
		{StateGagalKirim, StateTerkirim}:                true,
		{StateGagalKirim, StateDrafDisusun}:             true,
	}

	for _, from := range allStates {
		for _, to := range allStates {
			expected := validPairs[[2]CaseState{from, to}]
			got := CanTransition(from, to)
			if got != expected {
				t.Errorf("CanTransition(%s, %s) = %v, want %v", from, to, got, expected)
			}

			err := ValidateTransition(from, to)
			if expected && err != nil {
				t.Errorf("ValidateTransition(%s, %s) unexpected error: %v", from, to, err)
			}
			if !expected {
				if err == nil {
					t.Errorf("ValidateTransition(%s, %s) expected error, got nil", from, to)
				} else if !errors.Is(err, ErrInvalidTransition) {
					t.Errorf("ValidateTransition(%s, %s) error = %v, want ErrInvalidTransition", from, to, err)
				}
			}
		}
	}

	// Unknown state must fail.
	if CanTransition(CaseState("unknown"), StateInvestigasi) {
		t.Error("expected unknown state transition to return false")
	}
	if err := ValidateTransition(StateDugaan, CaseState("unknown")); !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("expected ErrInvalidTransition for unknown target, got %v", err)
	}
}

func TestIsApproverRole(t *testing.T) {
	tests := []struct {
		role UserRole
		want bool
	}{
		{RoleCTO, true},
		{RoleBackupApprover, true},
		{RoleEngineer, false},
		{UserRole("admin"), false},
		{UserRole(""), false},
	}

	for _, tc := range tests {
		if got := IsApproverRole(tc.role); got != tc.want {
			t.Errorf("IsApproverRole(%q) = %v, want %v", tc.role, got, tc.want)
		}
	}
}

func TestCheckSeparationOfDuties(t *testing.T) {
	tests := []struct {
		name           string
		actorID        string
		actorRole      UserRole
		involvedUserID string
		wantErr        error
	}{
		{
			name:           "CTO approves engineer case",
			actorID:        "usr-cto",
			actorRole:      RoleCTO,
			involvedUserID: "usr-eng",
			wantErr:        nil,
		},
		{
			name:           "Backup approver approves CTO case (SoD fallback)",
			actorID:        "usr-ceo",
			actorRole:      RoleBackupApprover,
			involvedUserID: "usr-cto",
			wantErr:        nil,
		},
		{
			name:           "CTO approves external report with empty involvedUserID",
			actorID:        "usr-cto",
			actorRole:      RoleCTO,
			involvedUserID: "",
			wantErr:        nil,
		},
		{
			name:           "CTO cannot approve own case",
			actorID:        "usr-cto",
			actorRole:      RoleCTO,
			involvedUserID: "usr-cto",
			wantErr:        ErrSeparationOfDuties,
		},
		{
			name:           "Backup approver cannot approve own case",
			actorID:        "usr-ceo",
			actorRole:      RoleBackupApprover,
			involvedUserID: "usr-ceo",
			wantErr:        ErrSeparationOfDuties,
		},
		{
			name:           "Engineer cannot approve any case",
			actorID:        "usr-eng",
			actorRole:      RoleEngineer,
			involvedUserID: "usr-other",
			wantErr:        ErrUnauthorizedRole,
		},
		{
			name:           "Empty actor ID fails",
			actorID:        "",
			actorRole:      RoleCTO,
			involvedUserID: "usr-eng",
			wantErr:        ErrMissingActor,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := CheckSeparationOfDuties(tc.actorID, tc.actorRole, tc.involvedUserID)
			if tc.wantErr == nil {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got error %v, want %v", err, tc.wantErr)
			}
		})
	}
}
