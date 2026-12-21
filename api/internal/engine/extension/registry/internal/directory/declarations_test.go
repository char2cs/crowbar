package directory_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/directory"
)

func offering(
	id extension.ID,
	refs ...string,
) contribution.Offer {
	provides := make([]contribution.Interface, 0, len(refs))
	for _, ref := range refs {
		provides = append(provides, contribution.Interface{Ref: ref})
	}
	return contribution.Offer{ID: id, Provides: provides}
}

func TestAddHoldsADeclarationThatIsOff(t *testing.T) {
	tests := []struct {
		name  string
		prep  func(held *directory.Declarations)
		code  problem.Code
		avail bool
	}{
		{"a new offer", func(*directory.Declarations) {}, "", false},
		{"an offer held off is replaced", func(held *directory.Declarations) { held.Hold(offering("alpha")) }, "", false},
		{"an offer that is served is refused", func(held *directory.Declarations) { held.Serve(offering("alpha")) }, problem.InvalidArgument, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			held := directory.New()
			tt.prep(held)

			err := held.Add(offering("alpha"))

			requireCode(t, err, tt.code)
			declared, ok := held.Lookup("alpha")
			require.True(t, ok)
			assert.Equal(t, tt.avail, declared.Available)
		})
	}
}

func TestDeclarationLifecycle(t *testing.T) {
	tests := []struct {
		name string
		do   func(held *directory.Declarations)
		ok   bool
		on   bool
	}{
		{"hold", func(held *directory.Declarations) { held.Hold(offering("alpha")) }, true, false},
		{"serve", func(held *directory.Declarations) { held.Serve(offering("alpha")) }, true, true},
		{"activate", func(held *directory.Declarations) {
			held.Hold(offering("alpha"))
			held.Activate("alpha")
		}, true, true},
		{"deactivate", func(held *directory.Declarations) {
			held.Serve(offering("alpha"))
			held.Deactivate("alpha")
		}, true, false},
		{"activate an unknown id", func(held *directory.Declarations) { held.Activate("alpha") }, false, false},
		{"forget", func(held *directory.Declarations) {
			held.Serve(offering("alpha"))
			held.Forget("alpha")
		}, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			held := directory.New()

			tt.do(held)

			declared, ok := held.Lookup("alpha")
			assert.Equal(t, tt.ok, ok)
			assert.Equal(t, tt.on, declared.Available)
		})
	}
}

func TestInstalledListsDeclaredIDsSorted(t *testing.T) {
	held := directory.New()
	assert.Empty(t, held.Installed())

	held.Hold(offering("beta"))
	held.Hold(offering("alpha"))

	assert.Equal(t, []extension.ID{"alpha", "beta"}, held.Installed())
	held.Forget("alpha")
	assert.Equal(t, []extension.ID{"beta"}, held.Installed())
}

func requireCode(
	t *testing.T,
	err error,
	code problem.Code,
) {
	t.Helper()
	if code == "" {
		require.NoError(t, err)
		return
	}
	require.Error(t, err)
	assert.Equal(t, code, problem.CodeOf(err))
}
