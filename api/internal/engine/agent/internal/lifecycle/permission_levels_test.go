package lifecycle_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

func permissionLadder() []string {
	return []string{"guarded", "trusted", "full-auto"}
}

func TestPermissionLevelsResolve(t *testing.T) {
	tests := []struct {
		name      string
		available []string
		desired   string
		want      string
	}{
		{name: "desired is offered", available: []string{"guarded", "full-auto"}, desired: "full-auto", want: "full-auto"},
		{name: "next level up when desired is missing", available: []string{"full-auto"}, desired: "guarded", want: "full-auto"},
		{name: "wraps to the lowest when nothing above", available: []string{"guarded"}, desired: "full-auto", want: "guarded"},
		{name: "unknown desired starts from the lowest", available: []string{"trusted"}, desired: "bespoke", want: "trusted"},
		{name: "nothing offered keeps desired", available: nil, desired: "trusted", want: "trusted"},
	}
	levels := lifecycle.NewPermissionLevels(permissionLadder())
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, levels.Resolve(tc.available, tc.desired))
		})
	}
}

func TestPermissionLevelsAvailable(t *testing.T) {
	declared := &descriptor.PermissionSpec{Levels: map[string]descriptor.PermissionLevelSpec{
		"full-auto": {},
		"guarded":   {},
		"bespoke":   {},
	}}
	tests := []struct {
		name string
		d    *spawn.AliasDescriptor
		want []string
	}{
		{name: "no descriptor", d: nil, want: nil},
		{name: "no levels declared", d: &spawn.AliasDescriptor{}, want: nil},
		{name: "ladder order, ladder names only", d: &spawn.AliasDescriptor{PermissionLevels: declared}, want: []string{"guarded", "full-auto"}},
	}
	levels := lifecycle.NewPermissionLevels(permissionLadder())
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, levels.Available(tc.d))
		})
	}
}
