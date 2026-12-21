package contract_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witlog "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/log"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type recordedStatus struct {
	lines   map[extension.ID][]contract.LogStatusLine
	failure error
}

func (r *recordedStatus) Replace(
	_ context.Context,
	extension extension.ID,
	lines []contract.LogStatusLine,
) error {
	r.lines[extension] = lines
	return r.failure
}

func newLog(
	out *bytes.Buffer,
	clock scope.ContextClock,
	status contract.LogStatus,
) *contract.Log {
	logger := slog.New(slog.NewJSONHandler(out, &slog.HandlerOptions{Level: slog.LevelDebug}))
	return contract.NewLog(owner, logger, clock, status)
}

func reportAll(
	log *contract.Log,
	batches [][]witabi.Tuple2[wittypes.Tone, string],
) error {
	for _, lines := range batches {
		if err := log.Status(callContext(), lines); err != nil {
			return err
		}
	}
	return nil
}

func TestLogWrite(t *testing.T) {
	tests := []struct {
		name  string
		level witlog.Level
		want  string
	}{
		{name: "debug", level: witlog.LevelDebug, want: `"level":"DEBUG"`},
		{name: "info", level: witlog.LevelInfo, want: `"level":"INFO"`},
		{name: "warn", level: witlog.LevelWarn, want: `"level":"WARN"`},
		{name: "error", level: witlog.LevelError, want: `"level":"ERROR"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer

			err := newLog(&out, &steppingClock{now: epoch()}, &recordedStatus{}).Write(callContext(), tt.level, "hello")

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

	err := newLog(&out, &steppingClock{now: epoch()}, &recordedStatus{}).Write(context.Background(), witlog.LevelInfo, "hello")

	require.NoError(t, err)
	require.Contains(t, out.String(), `"trace":""`)
}

func TestLogStatusReplacesTheLines(t *testing.T) {
	tests := []struct {
		name    string
		batches [][]witabi.Tuple2[wittypes.Tone, string]
		want    []contract.LogStatusLine
	}{
		{
			name:    "one line",
			batches: [][]witabi.Tuple2[wittypes.Tone, string]{{{F0: wittypes.ToneWarning, F1: "Not signed in"}}},
			want:    []contract.LogStatusLine{{Tone: wittypes.ToneWarning, Text: "Not signed in"}},
		},
		{
			name: "a later call replaces the earlier lines",
			batches: [][]witabi.Tuple2[wittypes.Tone, string]{
				{{F0: wittypes.ToneWarning, F1: "old"}},
				{{F0: wittypes.TonePositive, F1: "ok"}},
			},
			want: []contract.LogStatusLine{{Tone: wittypes.TonePositive, Text: "ok"}},
		},
		{
			name:    "an empty list clears them",
			batches: [][]witabi.Tuple2[wittypes.Tone, string]{{{F0: wittypes.ToneWarning, F1: "old"}}, {}},
			want:    []contract.LogStatusLine{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status := &recordedStatus{lines: map[extension.ID][]contract.LogStatusLine{}}
			log := newLog(&bytes.Buffer{}, &steppingClock{now: epoch()}, status)

			require.NoError(t, reportAll(log, tt.batches))

			require.Equal(t, tt.want, status.lines[owner])
		})
	}
}

func TestLogStatusSurfacesBoardFailure(t *testing.T) {
	status := &recordedStatus{lines: map[extension.ID][]contract.LogStatusLine{}, failure: errors.New("disk")}

	err := newLog(&bytes.Buffer{}, &steppingClock{now: epoch()}, status).Status(callContext(), nil)

	require.ErrorIs(t, err, status.failure)
}

func TestLogWriteDropsPastTheQuotaAndCountsIt(t *testing.T) {
	var out bytes.Buffer
	clock := &steppingClock{now: epoch()}
	log := newLog(&out, clock, &recordedStatus{})
	chunk := strings.Repeat("x", 1<<19)

	for range 3 {
		require.NoError(t, log.Write(callContext(), witlog.LevelInfo, chunk))
	}

	require.Equal(t, uint64(1), log.Dropped())
	require.Equal(t, 2, strings.Count(out.String(), `"msg"`))
}
