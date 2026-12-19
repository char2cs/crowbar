package fault_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/host/fault"
)

func TestWireMapsEveryFaultKindToItsWireError(t *testing.T) {
	cases := []struct {
		name string
		err  error
		is   func(wire types.Error) bool
	}{
		{"unavailable", fake.NewError(fake.KindUnavailable, "x"), func(wire types.Error) bool { return wire.Unavailable() != nil }},
		{"invalid", fake.NewError(fake.KindInvalid, "x"), func(wire types.Error) bool { return wire.Invalid() != nil }},
		{"not found", fake.NewError(fake.KindNotFound, "x"), func(wire types.Error) bool { return wire.NotFound() != nil }},
		{"conflict", fake.Error{Kind: fake.KindConflict, Revision: 4}, func(wire types.Error) bool { return *wire.Conflict() == 4 }},
		{"timeout", fake.NewError(fake.KindTimeout, ""), func(wire types.Error) bool { return wire.Timeout() }},
		{"cancelled", fake.NewError(fake.KindCancelled, ""), func(wire types.Error) bool { return wire.Cancelled() }},
		{"full", fake.NewError(fake.KindFull, ""), func(wire types.Error) bool { return wire.Full() }},
		{"denied", fake.NewError(fake.KindDeniedRefused, "x"), func(wire types.Error) bool { return wire.Denied() != nil }},
		{"failed", fake.NewError(fake.KindFailed, "x"), func(wire types.Error) bool { return wire.Failed() != nil }},
		{"foreign", errors.New("boom"), func(wire types.Error) bool { return *wire.Failed() == "boom" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if wire := fault.Wire(tc.err); !tc.is(wire) {
				t.Fatalf("unexpected wire error %v", wire)
			}
		})
	}
}
