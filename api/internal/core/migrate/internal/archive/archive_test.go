package archive

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestVerify_ComparesTheArchiveWithTheDigestsItWasWrittenWith(t *testing.T) {
	path := filepath.Join(t.TempDir(), "b.tar.gz")
	a, err := Write(path, func(a *Writer) error { return a.AddBytes("LAYOUT", []byte("1\n")) })
	require.NoError(t, err)
	layout := a.Sums()["LAYOUT"]
	cases := []struct {
		name string
		want Digests
		fail string
	}{
		{name: "as written", want: a.Sums()},
		{name: "an extra entry", want: Digests{"LAYOUT": layout, "state/view.db": layout}, fail: "does not read back as written"},
		{name: "a different digest", want: Digests{"LAYOUT": {1}}, fail: "does not read back as written"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireFailure(t, tc.fail, Verify(path, tc.want))
		})
	}
}

func requireFailure(
	t *testing.T,
	fail string,
	err error,
) {
	t.Helper()
	if fail == "" {
		require.NoError(t, err)
		return
	}
	require.ErrorContains(t, err, fail)
}
