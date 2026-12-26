package descriptor

import (
	"bytes"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type failingWriter struct{ calls int }

func (f *failingWriter) Write([]byte) (
	int,
	error,
) {
	f.calls++
	return 0, errors.New("disk full")
}

func TestStickyWriter_ReportNamesTheSourceAndStatus(t *testing.T) {
	cases := []struct {
		name   string
		report descriptor.Report
		want   string
	}{
		{"shipped ok", descriptor.Report{ID: "claude"}, "claude (shipped): ok\n"},
		{"file ok", descriptor.Report{ID: "x", Source: "x.yaml"}, "x (x.yaml): ok\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			out := &stickyWriter{w: &buf}

			out.report(tc.report)

			require.NoError(t, out.err)
			assert.Equal(t, tc.want, buf.String())
		})
	}
}

func TestStickyWriter_KeepsTheFirstWriteError(t *testing.T) {
	w := &failingWriter{}
	out := &stickyWriter{w: w}

	out.printf("a")
	out.printf("b")

	require.Error(t, out.err)
	assert.Equal(t, 1, w.calls)
}
