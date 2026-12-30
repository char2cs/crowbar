package directory_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/directory"
)

const (
	forge   = "crowbar:forge/hosting"
	forge10 = forge + "@1.0.0"
	forge12 = forge + "@1.2.0"
	forge20 = forge + "@2.0.0"
)

func codeOf(
	t *testing.T,
	err error,
) problem.Code {
	t.Helper()
	if err == nil {
		return ""
	}
	return problem.CodeOf(err)
}

type testRouteCase struct {
	name      string
	requested string
	serve     bool
	provider  extension.ID
	code      problem.Code
}

func TestRoute(t *testing.T) {
	tests := []testRouteCase{
		{"compatible minor", forge10, true, "alpha", ""},
		{"requested minor too new", forge + "@1.3.0", true, "", problem.NotFound},
		{"other major", forge20, true, "", problem.NotFound},
		{"unknown interface", "crowbar:none/x@1.0.0", true, "", problem.NotFound},
		{"malformed", "forge", true, "", problem.InvalidArgument},
		{"provider off", forge10, false, "", problem.Unavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testRouteCase) run(
	t *testing.T,
) {
	held := directory.New()
	declare := held.Registering.Hold
	if tt.serve {
		declare = held.Activating.Serve
	}
	declare(offering("alpha", forge12), record.Position{})

	got, err := held.Routing.Route(tt.requested)

	assert.Equal(t, tt.code, codeOf(t, err))
	assert.Equal(t, tt.provider, got.Provider)
}

func TestProvisionsAreSortedByInterfaceThenProvider(t *testing.T) {
	held := directory.New()
	held.Activating.Serve(offering("beta", forge12), record.Position{Sequence: 1})
	held.Registering.Hold(offering("alpha", forge10, "crowbar:aaa/x@1.0.0"), record.Position{Sequence: 2})

	got := held.Routing.Provisions()

	require.Len(t, got, 3)
	assert.Equal(t, "crowbar:aaa/x", got[0].Interface)
	assert.Equal(t, []extension.ID{"beta", "alpha"}, []extension.ID{got[1].Provider, got[2].Provider})
	assert.Equal(t, []bool{true, false}, []bool{got[1].Available, got[2].Available})
}

type testRequireFreeCase struct {
	name  string
	serve []string
	offer []string
	code  problem.Code
}

func TestRequireFree(t *testing.T) {
	tests := []testRequireFreeCase{
		{"nothing served", nil, []string{forge10}, ""},
		{"same major served by another", []string{forge10}, []string{forge12}, problem.Forbidden},
		{"other major served", []string{forge10}, []string{forge20}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testRequireFreeCase) run(
	t *testing.T,
) {
	held := directory.New()
	if tt.serve != nil {
		held.Activating.Serve(offering("alpha", tt.serve...), record.Position{})
	}

	err := held.Looking.RequireFree(offering("beta", tt.offer...))

	assert.Equal(t, tt.code, codeOf(t, err))
}

func TestRequireFreeIgnoresTheOfferingExtension(t *testing.T) {
	held := directory.New()
	held.Activating.Serve(offering("alpha", forge10), record.Position{})

	require.NoError(t, held.Looking.RequireFree(offering("alpha", forge12)))
}

func TestValidateRefs(t *testing.T) {
	tests := []struct {
		name string
		refs []string
		code problem.Code
	}{
		{"none", nil, ""},
		{"well formed", []string{forge10}, ""},
		{"no version", []string{"forge"}, problem.InvalidArgument},
		{"empty name", []string{"@1.0.0"}, problem.InvalidArgument},
		{"empty major", []string{forge + "@"}, problem.InvalidArgument},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := directory.ValidateRefs(offering("alpha", tt.refs...))

			assert.Equal(t, tt.code, codeOf(t, err))
		})
	}
}
