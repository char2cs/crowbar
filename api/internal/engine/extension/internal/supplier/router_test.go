package supplier_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/supplier"
)

var _ interopport.InteropProviders = supplier.Router(nil)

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
	router := supplier.Router(func(
		_ context.Context,
		provider extension.ID,
		lane interopport.InteropLane,
		iface string,
		function string,
		args string,
		built model.Context,
		_ bound.ContextChain,
	) (
		string,
		error,
	) {
		got = []any{provider, lane, iface, function, args, built.SpaceID}
		return c.result, c.failure
	})

	result, err := router.Serve(
		t.Context(), "git", interopport.InteropBackgroundLane, "demo.iface", "fn", "[1]", model.Context{SpaceID: "space-1"}, bound.ContextChain{},
	)

	require.Equal(t, c.result, result)
	require.ErrorIs(t, err, c.failure)
	require.Equal(t, []any{extension.ID("git"), interopport.InteropBackgroundLane, "demo.iface", "fn", "[1]", "space-1"}, got)
}
