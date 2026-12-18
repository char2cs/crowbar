package loghost_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/eventhost/eventtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/loghost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/loghost/logtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/storagehost/storagetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope/scopetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func reportAll(
	log *loghost.Log,
	batches [][]runtime.Tuple2[runtime.Tone, string],
) error {
	for _, lines := range batches {
		if err := log.Status(storagetest.CallContext(), lines); err != nil {
			return err
		}
	}
	return nil
}

func TestLogWrite(t *testing.T) {
	tests := []struct {
		name  string
		level runtime.LogLevel
		want  string
	}{
		{name: "debug", level: runtime.LogLevelDebug, want: `"level":"DEBUG"`},
		{name: "info", level: runtime.LogLevelInfo, want: `"level":"INFO"`},
		{name: "warn", level: runtime.LogLevelWarn, want: `"level":"WARN"`},
		{name: "error", level: runtime.LogLevelError, want: `"level":"ERROR"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer

			err := logtest.NewLog(&out, &eventtest.SteppingClock{Current: scopetest.Epoch()}, &logtest.RecordedStatus{}).Write(storagetest.CallContext(), tt.level, "hello")

			require.NoError(t, err)
			require.Contains(t, out.String(), tt.want)
			require.Contains(t, out.String(), `"msg":"hello"`)
			require.Contains(t, out.String(), `"extension":"git"`)
			require.Contains(t, out.String(), `"trace":"trace-1"`)
		})
	}
}

func TestLogWriteOutsideACallCarriesNoTrace(t *testing.T) {
	var out bytes.Buffer

	err := logtest.NewLog(&out, &eventtest.SteppingClock{Current: scopetest.Epoch()}, &logtest.RecordedStatus{}).Write(context.Background(), runtime.LogLevelInfo, "hello")

	require.NoError(t, err)
	require.Contains(t, out.String(), `"trace":""`)
}

func TestLogStatusReplacesTheLines(t *testing.T) {
	tests := []struct {
		name    string
		batches [][]runtime.Tuple2[runtime.Tone, string]
		want    []loghost.StatusLine
	}{
		{
			name:    "one line",
			batches: [][]runtime.Tuple2[runtime.Tone, string]{{{F0: runtime.ToneWarning, F1: "Not signed in"}}},
			want:    []loghost.StatusLine{{Tone: runtime.ToneWarning, Text: "Not signed in"}},
		},
		{
			name: "a later call replaces the earlier lines",
			batches: [][]runtime.Tuple2[runtime.Tone, string]{
				{{F0: runtime.ToneWarning, F1: "old"}},
				{{F0: runtime.TonePositive, F1: "ok"}},
			},
			want: []loghost.StatusLine{{Tone: runtime.TonePositive, Text: "ok"}},
		},
		{
			name:    "an empty list clears them",
			batches: [][]runtime.Tuple2[runtime.Tone, string]{{{F0: runtime.ToneWarning, F1: "old"}}, {}},
			want:    []loghost.StatusLine{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status := &logtest.RecordedStatus{Lines: map[domain.ExtensionID][]loghost.StatusLine{}}
			log := logtest.NewLog(&bytes.Buffer{}, &eventtest.SteppingClock{Current: scopetest.Epoch()}, status)

			require.NoError(t, reportAll(log, tt.batches))

			require.Equal(t, tt.want, status.Lines[storagetest.Owner])
		})
	}
}

func TestLogStatusSurfacesBoardFailure(t *testing.T) {
	status := &logtest.RecordedStatus{Lines: map[domain.ExtensionID][]loghost.StatusLine{}, Failure: errors.New("disk")}

	err := logtest.NewLog(&bytes.Buffer{}, &eventtest.SteppingClock{Current: scopetest.Epoch()}, status).Status(storagetest.CallContext(), nil)

	require.ErrorIs(t, err, status.Failure)
}

func TestLogWriteDropsPastTheQuotaAndCountsIt(t *testing.T) {
	var out bytes.Buffer
	clock := &eventtest.SteppingClock{Current: scopetest.Epoch()}
	log := logtest.NewLog(&out, clock, &logtest.RecordedStatus{})
	chunk := strings.Repeat("x", 1<<19)

	for range 3 {
		require.NoError(t, log.Write(storagetest.CallContext(), runtime.LogLevelInfo, chunk))
	}

	require.Equal(t, uint64(1), log.Dropped())
	require.Equal(t, 2, strings.Count(out.String(), `"msg"`))
}
