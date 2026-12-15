package log_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/forge"
	"github.com/char2cs/crowbar/extensions/git/internal/host/log"
)

func TestStatusSinkReplacesLinesAndMapsTones(t *testing.T) {
	cases := []struct {
		name  string
		lines []forge.StatusLine
		want  []fake.StatusLine
	}{
		{
			"every tone",
			[]forge.StatusLine{
				{Tone: forge.TonePositive, Text: "Authenticated"},
				{Tone: forge.ToneWarning, Text: "Not installed"},
				{Tone: forge.ToneNegative, Text: "Not found"},
				{Tone: "other", Text: "plain"},
			},
			[]fake.StatusLine{
				{Tone: "positive", Text: "Authenticated"},
				{Tone: "warning", Text: "Not installed"},
				{Tone: "negative", Text: "Not found"},
				{Tone: "neutral", Text: "plain"},
			},
		},
		{"cleared", nil, nil},
	}
	sink := fake.NewLog()
	status := log.NewStatusSink(tableOf(sink))
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status.Status(tc.lines)
			requireEqual(t, sink.CurrentStatus(), tc.want)
		})
	}
}
