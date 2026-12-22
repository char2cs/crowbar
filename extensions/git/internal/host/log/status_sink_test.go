package log_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/toolcheck"
	"github.com/char2cs/crowbar/extensions/git/internal/host/log"
	fakelog "github.com/char2cs/crowbar/extensions/git/tests/fake/log"
)

type statusCase struct {
	name  string
	lines []toolcheck.StatusLine
	want  []fakelog.StatusLine
}

func TestStatusSinkReplacesLinesAndMapsTones(t *testing.T) {
	cases := []statusCase{
		{
			"every tone",
			[]toolcheck.StatusLine{
				{Tone: view.TonePositive, Text: "Authenticated"},
				{Tone: view.ToneWarning, Text: "Not installed"},
				{Tone: view.ToneNegative, Text: "Not found"},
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
		status.Status(tc.lines)
		requireEqual(t, sink.CurrentStatus(), tc.want)
	}
}
