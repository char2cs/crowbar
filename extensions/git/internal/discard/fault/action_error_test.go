package fault_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/risk"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

type actionErrorMapsEachFailureToItsGuestKindCase struct {
	name     string
	in       error
	wantKind problem.ErrorKind
	wantMsg  string
}

func (tc actionErrorMapsEachFailureToItsGuestKindCase) run(t *testing.T) {
	var got problem.Error
	failed := !errors.As(fault.ActionError(tc.in), &got) || got.Kind != tc.wantKind || got.Message != tc.wantMsg
	if failed {
		t.Fatalf("ActionError = %+v", got)
	}
}

func TestActionErrorMapsEachFailureToItsGuestKind(t *testing.T) {
	other := errors.New("other")
	tests := []actionErrorMapsEachFailureToItsGuestKindCase{
		{name: "work at risk", in: fault.WorkAtRiskError{Risks: []risk.BranchRisk{{Risk: risk.Risk{UncommittedFiles: 2}}}}, wantKind: problem.KindRefused, wantMsg: problem.WorkAtRiskReason + " 2 uncommitted files"},
		{name: "refused", in: fmt.Errorf("wrapped: %w", fault.RefusedError{Key: "k", Reason: "no"}), wantKind: problem.KindRefused, wantMsg: "no"},
		{name: "busy", in: fault.BusyError{Key: "k"}, wantKind: problem.KindRefused, wantMsg: fault.BusyError{Key: "k"}.Error()},
		{name: "missing", in: fault.NotFoundError{Key: "k"}, wantKind: problem.KindNotFound, wantMsg: fault.NotFoundError{Key: "k"}.Error()},
		{name: "working", in: fault.ErrWorking, wantKind: problem.KindRefused, wantMsg: fault.ErrWorking.Error()},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
	if got := fault.ActionError(other); !errors.Is(got, other) || errors.Unwrap(got) != nil {
		t.Fatalf("unknown error = %v", got)
	}
}
