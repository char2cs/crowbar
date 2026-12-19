package fixture

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
)

func Pos() span.Position {
	return span.Position{Line: 2, Character: 5}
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
	locs []span.Location,
) (paths []string) {
	for _, loc := range locs {
		paths = append(paths, loc.FilePath)
	}
	return paths
}
