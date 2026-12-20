package fault_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	domainfault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/host/fault"
)

type wireMapsEveryFaultKindToItsWireErrorCase struct {
	name string
	err  error
	is   func(wire types.Error) bool
}

func (tc wireMapsEveryFaultKindToItsWireErrorCase) run(t *testing.T) {
	if wire := fault.Wire(tc.err); !tc.is(wire) {
		t.Fatalf("unexpected wire error %v", wire)
	}
}

func TestWireMapsEveryFaultKindToItsWireError(t *testing.T) {
	cases := []wireMapsEveryFaultKindToItsWireErrorCase{
		{"unavailable", domainfault.NewError(domainfault.KindUnavailable, "x"), func(wire types.Error) bool { return wire.Unavailable() != nil }},
		{"invalid", domainfault.NewError(domainfault.KindInvalid, "x"), func(wire types.Error) bool { return wire.Invalid() != nil }},
		{"not found", domainfault.NewError(domainfault.KindNotFound, "x"), func(wire types.Error) bool { return wire.NotFound() != nil }},
		{"conflict", domainfault.Error{Kind: domainfault.KindConflict, Revision: 4}, func(wire types.Error) bool { return *wire.Conflict() == 4 }},
		{"timeout", domainfault.NewError(domainfault.KindTimeout, ""), func(wire types.Error) bool { return wire.Timeout() }},
		{"cancelled", domainfault.NewError(domainfault.KindCancelled, ""), func(wire types.Error) bool { return wire.Cancelled() }},
		{"full", domainfault.NewError(domainfault.KindFull, ""), func(wire types.Error) bool { return wire.Full() }},
		{"denied", domainfault.NewError(domainfault.KindDeniedRefused, "x"), func(wire types.Error) bool { return wire.Denied() != nil }},
		{"failed", domainfault.NewError(domainfault.KindFailed, "x"), func(wire types.Error) bool { return wire.Failed() != nil }},
		{"foreign", errors.New("boom"), func(wire types.Error) bool { return *wire.Failed() == "boom" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
