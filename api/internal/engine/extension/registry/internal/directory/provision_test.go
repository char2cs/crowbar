package directory_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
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

func TestRoute(t *testing.T) {
	tests := []struct {
		name      string
		requested string
		serve     bool
		provider  domain.ExtensionID
		code      problem.Code
	}{
		{"compatible minor", forge10, true, "alpha", ""},
		{"requested minor too new", forge + "@1.3.0", true, "", problem.NotFound},
		{"other major", forge20, true, "", problem.NotFound},
		{"unknown interface", "crowbar:none/x@1.0.0", true, "", problem.NotFound},
		{"malformed", "forge", true, "", problem.InvalidArgument},
		{"provider off", forge10, false, "", problem.Unavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			held := directory.New()
			if tt.serve {
				held.Serve(offering("alpha", forge12))
			} else {
				held.Hold(offering("alpha", forge12))
			}

			got, err := held.Route(tt.requested)

			assert.Equal(t, tt.code, codeOf(t, err))
			assert.Equal(t, tt.provider, got.Provider)
		})
	}
}

func TestProvisionsAreSortedByInterfaceThenProvider(t *testing.T) {
	held := directory.New()
	held.Serve(offering("beta", forge12))
	held.Hold(offering("alpha", forge10, "crowbar:aaa/x@1.0.0"))

	got := held.Provisions()

	require.Len(t, got, 3)
	assert.Equal(t, "crowbar:aaa/x", got[0].Interface)
	assert.Equal(t, []domain.ExtensionID{"alpha", "beta"}, []domain.ExtensionID{got[1].Provider, got[2].Provider})
	assert.Equal(t, []bool{false, true}, []bool{got[1].Available, got[2].Available})
}

func TestRequireFree(t *testing.T) {
	tests := []struct {
		name  string
		serve []string
		offer []string
		code  problem.Code
	}{
		{"nothing served", nil, []string{forge10}, ""},
		{"same major served by another", []string{forge10}, []string{forge12}, problem.Forbidden},
		{"other major served", []string{forge10}, []string{forge20}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			held := directory.New()
			if tt.serve != nil {
				held.Serve(offering("alpha", tt.serve...))
			}

			err := held.RequireFree(offering("beta", tt.offer...))

			assert.Equal(t, tt.code, codeOf(t, err))
		})
	}
}

func TestRequireFreeIgnoresTheOfferingExtension(t *testing.T) {
	held := directory.New()
	held.Serve(offering("alpha", forge10))

	require.NoError(t, held.RequireFree(offering("alpha", forge12)))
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
			err := directory.New().ValidateRefs(offering("alpha", tt.refs...))

			assert.Equal(t, tt.code, codeOf(t, err))
		})
	}
}
