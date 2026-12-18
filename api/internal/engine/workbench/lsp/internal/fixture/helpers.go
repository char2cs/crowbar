package fixture

import (
	"testing"

	"github.com/stretchr/testify/require"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

func Pos() domlsp.Position {
	return domlsp.Position{Line: 2, Character: 5}
}

func As[T any](
	t *testing.T,
	v any,
) (got T) {
	t.Helper()
	got, ok := v.(T)
	require.Truef(t, ok, "got %T, want %T", v, got)
	return got
}

func MethodsOf(
	calls []Call,
) (methods []string) {
	for _, c := range calls {
		methods = append(methods, c.Method)
	}
	return methods
}

func FilePaths(
	locs []domlsp.Location,
) (paths []string) {
	for _, loc := range locs {
		paths = append(paths, loc.FilePath)
	}
	return paths
}
