package fault_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/risk"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func TestActionErrorMapsEachFailureToItsGuestKind(t *testing.T) {
	other := errors.New("other")
	tests := []struct {
		name     string
		in       error
		wantKind guest.ErrorKind
		wantMsg  string
	}{
		{name: "work at risk", in: fault.WorkAtRiskError{Risks: []risk.BranchRisk{{Risk: risk.Risk{UncommittedFiles: 2}}}}, wantKind: guest.KindRefused, wantMsg: guest.WorkAtRiskReason + " 2 uncommitted files"},
		{name: "refused", in: fmt.Errorf("wrapped: %w", fault.RefusedError{Key: "k", Reason: "no"}), wantKind: guest.KindRefused, wantMsg: "no"},
		{name: "busy", in: fault.BusyError{Key: "k"}, wantKind: guest.KindRefused, wantMsg: fault.BusyError{Key: "k"}.Error()},
		{name: "missing", in: fault.NotFoundError{Key: "k"}, wantKind: guest.KindNotFound, wantMsg: fault.NotFoundError{Key: "k"}.Error()},
		{name: "working", in: fault.ErrWorking, wantKind: guest.KindRefused, wantMsg: fault.ErrWorking.Error()},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var got guest.Error
			if !errors.As(fault.ActionError(tc.in), &got) || got.Kind != tc.wantKind || got.Message != tc.wantMsg {
				t.Fatalf("ActionError = %+v", got)
			}
		})
	}
	if got := fault.ActionError(other); got != other {
		t.Fatalf("unknown error = %v", got)
	}
}
