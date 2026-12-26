package check

import (
	"testing"

	witfolders "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/folders"
	witfs "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/fs"
	witrandom "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/random"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
	witwallclock "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/wallclock"

	"github.com/partite-ai/wacogo"
	"github.com/stretchr/testify/require"
)

func TestImportAllowed(t *testing.T) {
	tests := []struct {
		name   string
		module string
		want   bool
	}{
		{name: "world interface", module: witfolders.ID, want: true},
		{name: "world types", module: wittypes.ID, want: true},
		{name: "world wall clock", module: witwallclock.ID, want: true},
		{name: "world random", module: witrandom.ID, want: true},
		{name: "stub poll", module: "wasi:io/poll@0.2.0", want: true},
		{name: "stub filesystem", module: "wasi:filesystem/types@0.2.0", want: true},
		{name: "stub monotonic clock", module: "wasi:clocks/monotonic-clock@0.2.0", want: true},
		{name: "stub other patch version", module: "wasi:cli/stdout@0.2.3", want: true},
		{name: "world wall clock patch version", module: "wasi:clocks/wall-clock@0.2.12", want: true},
		{name: "world random patch version", module: "wasi:random/random@0.2.12", want: true},
		{name: "stub next minor", module: "wasi:cli/stdout@0.3.0", want: false},
		{name: "stub next major", module: "wasi:io/poll@1.0.0", want: false},
		{name: "world wall clock next minor", module: "wasi:clocks/wall-clock@0.3.0", want: false},
		{name: "sockets", module: "wasi:sockets/tcp@0.2.0", want: false},
		{name: "http", module: "wasi:http/types@0.2.0", want: false},
		{name: "insecure random", module: "wasi:random/insecure@0.2.0", want: false},
		{name: "unknown interface", module: "acme:thing/widget@1.0.0", want: false},
		{name: "world interface other version", module: "crowbar:extension/folders@2.0.0", want: false},
		{name: "empty", module: "", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, importAllowed(tt.module))
		})
	}
}

func verifyCheck(
	t *testing.T,
	imports []wacogo.ImportDesc,
	wantName string,
) {
	t.Helper()
	err := Imports(imports)
	if wantName == "" {
		require.NoError(t, err)
		return
	}
	var rejected *ImportError
	require.ErrorAs(t, err, &rejected)
	require.Equal(t, wantName, rejected.Name)
	require.ErrorIs(t, err, ErrNotAllowed)
	require.Contains(t, err.Error(), wantName)
}

func TestCheckImports(t *testing.T) {
	tests := []struct {
		name     string
		imports  []wacogo.ImportDesc
		wantName string
	}{
		{name: "none"},
		{
			name:    "all allowed",
			imports: []wacogo.ImportDesc{{Name: witfs.ID}, {Name: "wasi:io/streams@0.2.0"}},
		},
		{
			name:     "first rejected is named",
			imports:  []wacogo.ImportDesc{{Name: witfs.ID}, {Name: "wasi:sockets/udp@0.2.0"}, {Name: "acme:x/y@1.0.0"}},
			wantName: "wasi:sockets/udp@0.2.0",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { verifyCheck(t, tt.imports, tt.wantName) })
	}
}
