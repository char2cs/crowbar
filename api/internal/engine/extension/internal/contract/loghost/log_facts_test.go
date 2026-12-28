package loghost_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/loghost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	witlog "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/log"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestLogFactsAreHandedOnWithinTheirLimits(t *testing.T) {
	note := "Run gh auth login"
	long := strings.Repeat("x", 4096)
	accented := "x" + strings.Repeat("é", 4096)
	many := make([]witlog.Fact, quota.MaxFactRows+1)
	kept := make([]loghost.LogFact, quota.MaxFactRows)
	tests := []struct {
		name  string
		title string
		rows  []witlog.Fact
		want  loghost.LogFacts
	}{
		{
			name:  "a row with and without a note",
			title: "Programs",
			rows: []witlog.Fact{
				{Label: "GitHub CLI", Value: "Signed out", Tone: wittypes.ToneWarning, Note: &note},
				{Label: "Git", Value: "2.54.0", Tone: wittypes.TonePositive},
			},
			want: loghost.LogFacts{Title: "Programs", Rows: []loghost.LogFact{
				{Label: "GitHub CLI", Value: "Signed out", Tone: wittypes.ToneWarning, Note: note},
				{Label: "Git", Value: "2.54.0", Tone: wittypes.TonePositive},
			}},
		},
		{name: "no rows carry no title", title: "Programs", want: loghost.LogFacts{}},
		{name: "rows past the limit are dropped", rows: many, want: loghost.LogFacts{Rows: kept}},
		{
			name:  "long texts are cut",
			title: long,
			rows:  []witlog.Fact{{Label: long, Value: long, Note: &long}},
			want: loghost.LogFacts{
				Title: long[:quota.MaxFactNameBytes],
				Rows: []loghost.LogFact{{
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
			want:  loghost.LogFacts{Title: accented[:quota.MaxFactNameBytes-1], Rows: []loghost.LogFact{{}}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status := &recordedStatus{facts: map[extension.ID]loghost.LogFacts{}}
			log := newLog(&bytes.Buffer{}, &steppingClock{now: epoch()}, status)

			require.NoError(t, log.Facts(callContext(), tt.title, tt.rows))

			require.Equal(t, tt.want, status.facts[owner])
		})
	}
}

func TestLogFactsAreNamedAsTheWITNamesThem(t *testing.T) {
	held := loghost.LogFacts{Title: "Programs", Rows: []loghost.LogFact{{Label: "Git", Value: "2", Tone: wittypes.ToneNegative, Note: "n"}}}

	require.Equal(t, notice.Facts{Title: "Programs", Rows: []notice.Fact{{Label: "Git", Value: "2", Tone: "negative", Note: "n"}}}, held.Named())
	require.Zero(t, loghost.LogFacts{}.Named())
}
