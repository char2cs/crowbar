package log_test

import (
	"testing"

	fakelog "github.com/char2cs/crowbar/extensions/git/internal/fake/log"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/check"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/tile"
	"github.com/char2cs/crowbar/extensions/git/internal/host/log"
)

func TestStatusSinkReplacesLinesAndMapsTones(t *testing.T) {
	cases := []struct {
		name  string
		lines []check.StatusLine
		want  []fakelog.StatusLine
	}{
		{
			"every tone",
			[]check.StatusLine{
				{Tone: tile.TonePositive, Text: "Authenticated"},
				{Tone: tile.ToneWarning, Text: "Not installed"},
				{Tone: tile.ToneNegative, Text: "Not found"},
				{Tone: "other", Text: "plain"},
			},
			[]fakelog.StatusLine{
				{Tone: "positive", Text: "Authenticated"},
				{Tone: "warning", Text: "Not installed"},
				{Tone: "negative", Text: "Not found"},
				{Tone: "neutral", Text: "plain"},
			},
		},
		{"cleared", nil, nil},
	}
	sink := fakelog.NewLog()
	status := log.NewStatusSink(tableOf(sink))
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status.Status(tc.lines)
			requireEqual(t, sink.CurrentStatus(), tc.want)
		})
	}
}
