package interop_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/interop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

var _ contract.InteropProviders = interop.Router(nil)

type routerCase struct {
	name    string
	result  string
	failure error
}

func TestRouter_ServeForwardsEveryArgumentAndTheOutcome(t *testing.T) {
	tests := []routerCase{
		{"an answer", "{}", nil},
		{"a refusal", "", errors.New("refused")},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c routerCase) check(t *testing.T) {
	var got []any
	router := interop.Router(func(
		_ context.Context,
		provider domain.ExtensionID,
		lane contract.InteropLane,
		iface string,
		function string,
		args string,
		built model.Context,
		_ contract.ContextChain,
	) (
		string,
		error,
	) {
		got = []any{provider, lane, iface, function, args, built.SpaceID}
		return c.result, c.failure
	})

	result, err := router.Serve(
		t.Context(), "git", contract.InteropBackgroundLane, "demo.iface", "fn", "[1]", model.Context{SpaceID: "space-1"}, contract.ContextChain{},
	)

	require.Equal(t, c.result, result)
	require.ErrorIs(t, err, c.failure)
	require.Equal(t, []any{domain.ExtensionID("git"), contract.InteropBackgroundLane, "demo.iface", "fn", "[1]", "space-1"}, got)
}
