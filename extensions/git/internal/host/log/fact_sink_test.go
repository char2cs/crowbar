package log_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/toolcheck"
	"github.com/char2cs/crowbar/extensions/git/internal/host/log"
	fakelog "github.com/char2cs/crowbar/extensions/git/tests/fake/log"
)

type factsCase struct {
	name  string
	facts []toolcheck.Fact
	want  []fakelog.Fact
}

func TestFactSinkReplacesFactsAndMapsThem(t *testing.T) {
	cases := []factsCase{
		{
			"every tone",
			[]toolcheck.Fact{
				{Label: "Git", Value: "2.54.0", Tone: view.TonePositive},
				{Label: "GitHub CLI", Value: "Signed out", Tone: view.ToneWarning, Note: "Run gh auth login"},
				{Label: "a", Value: "b", Tone: view.ToneNegative},
				{Label: "c", Value: "d", Tone: "other"},
			},
			[]fakelog.Fact{
				{Label: "Git", Value: "2.54.0", Tone: "positive"},
				{Label: "GitHub CLI", Value: "Signed out", Tone: "warning", Note: "Run gh auth login"},
				{Label: "a", Value: "b", Tone: "negative"},
				{Label: "c", Value: "d", Tone: "neutral"},
			},
		},
		{"cleared", nil, nil},
	}
	sink := fakelog.NewLog()
	facts := log.NewFactSink(tableOf(sink))
	for _, tc := range cases {
		facts.Facts("Programs", tc.facts)
		requireEqual(t, sink.FactsTitle(), "Programs")
		requireEqual(t, sink.CurrentFacts(), tc.want)
	}
}
