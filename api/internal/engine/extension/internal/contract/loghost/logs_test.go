package loghost_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/loghost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/loghost/logstatus"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witlog "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/log"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type recordedStatus struct {
	lines   map[extension.ID][]logstatus.Line
	facts   map[extension.ID]logstatus.Facts
	failure error
}

func (r *recordedStatus) ReplaceFacts(
	_ context.Context,
	owner extension.ID,
	facts logstatus.Facts,
) error {
	if r.facts != nil {
		r.facts[owner] = facts
	}
	return r.failure
}

func (r *recordedStatus) Replace(
	_ context.Context,
	owner extension.ID,
	lines []logstatus.Line,
) error {
	r.lines[owner] = lines
	return r.failure
}

func newLog(
	out *bytes.Buffer,
	clock scope.ContextClock,
	status logstatus.Status,
) witlog.Host {
	logger := slog.New(slog.NewJSONHandler(out, &slog.HandlerOptions{Level: slog.LevelDebug}))
	return loghost.New(owner, logger, clock, status)
}

func reportAll(
	log witlog.Host,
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
		want    []logstatus.Line
	}{
		{
			name:    "one line",
			batches: [][]witabi.Tuple2[wittypes.Tone, string]{{{F0: wittypes.ToneWarning, F1: "Not signed in"}}},
			want:    []logstatus.Line{{Tone: wittypes.ToneWarning, Text: "Not signed in"}},
		},
		{
			name: "a later call replaces the earlier lines",
			batches: [][]witabi.Tuple2[wittypes.Tone, string]{
				{{F0: wittypes.ToneWarning, F1: "old"}},
				{{F0: wittypes.TonePositive, F1: "ok"}},
			},
			want: []logstatus.Line{{Tone: wittypes.TonePositive, Text: "ok"}},
		},
		{
			name:    "an empty list clears them",
			batches: [][]witabi.Tuple2[wittypes.Tone, string]{{{F0: wittypes.ToneWarning, F1: "old"}}, {}},
			want:    []logstatus.Line{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status := &recordedStatus{lines: map[extension.ID][]logstatus.Line{}}
			log := newLog(&bytes.Buffer{}, &steppingClock{now: epoch()}, status)

			require.NoError(t, reportAll(log, tt.batches))

			require.Equal(t, tt.want, status.lines[owner])
		})
	}
}

func TestLogStatusSurfacesBoardFailure(t *testing.T) {
	status := &recordedStatus{lines: map[extension.ID][]logstatus.Line{}, failure: errors.New("disk")}

	err := newLog(&bytes.Buffer{}, &steppingClock{now: epoch()}, status).Status(callContext(), nil)

	require.ErrorIs(t, err, status.failure)
}

func TestLogFactsAreHandedOnWithinTheirLimits(t *testing.T) {
	note := "Run gh auth login"
	long := strings.Repeat("x", 4096)
	accented := "x" + strings.Repeat("é", 4096)
	many := make([]witlog.Fact, quota.MaxFactRows+1)
	kept := make([]logstatus.Fact, quota.MaxFactRows)
	tests := []struct {
		name  string
		title string
		rows  []witlog.Fact
		want  logstatus.Facts
	}{
		{
			name:  "a row with and without a note",
			title: "Programs",
			rows: []witlog.Fact{
				{Label: "GitHub CLI", Value: "Signed out", Tone: wittypes.ToneWarning, Note: &note},
				{Label: "Git", Value: "2.54.0", Tone: wittypes.TonePositive},
			},
			want: logstatus.Facts{Title: "Programs", Rows: []logstatus.Fact{
				{Label: "GitHub CLI", Value: "Signed out", Tone: wittypes.ToneWarning, Note: note},
				{Label: "Git", Value: "2.54.0", Tone: wittypes.TonePositive},
			}},
		},
		{name: "no rows carry no title", title: "Programs", want: logstatus.Facts{}},
		{name: "rows past the limit are dropped", rows: many, want: logstatus.Facts{Rows: kept}},
		{
			name:  "long texts are cut",
			title: long,
			rows:  []witlog.Fact{{Label: long, Value: long, Note: &long}},
			want: logstatus.Facts{
				Title: long[:quota.MaxFactNameBytes],
				Rows: []logstatus.Fact{{
					Label: long[:quota.MaxFactNameBytes],
					Value: long[:quota.MaxFactTextBytes],
					Note:  long[:quota.MaxFactTextBytes],
				}},
			},
		},
		{
			name:  "a cut never splits a character",
			title: accented,
			rows:  []witlog.Fact{{}},
			want:  logstatus.Facts{Title: accented[:quota.MaxFactNameBytes-1], Rows: []logstatus.Fact{{}}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status := &recordedStatus{facts: map[extension.ID]logstatus.Facts{}}
			log := newLog(&bytes.Buffer{}, &steppingClock{now: epoch()}, status)

			require.NoError(t, log.Facts(callContext(), tt.title, tt.rows))

			require.Equal(t, tt.want, status.facts[owner])
		})
	}
}

func TestLogFactsSurfaceBoardFailure(t *testing.T) {
	status := &recordedStatus{failure: errors.New("disk")}

	err := newLog(&bytes.Buffer{}, &steppingClock{now: epoch()}, status).Facts(callContext(), "", nil)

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

	require.Equal(t, uint64(1), droppedOf(t, log))
	require.Equal(t, 2, strings.Count(out.String(), `"msg"`))
}
