package draft_test

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest/delta"
)

const toolOutputWindow = 64 << 10

func TestRowDraftALongToolOutputKeepsATailWindow(t *testing.T) {
	drafts := NewDrafts()
	line := strings.Repeat("é", 511) + "\n"
	got := ""
	for i := range 3 * toolOutputWindow / len(line) {
		text := fmt.Sprintf("%04d", i) + line[4:]
		deltaValue := delta.RowDraftDelta{TurnID: "T1", ID: "tool-1", Kind: delta.KindToolOutput, Text: text}
		got = observed(drafts, deltaValue)
	}

	assert.LessOrEqual(t, len(got), toolOutputWindow+64, "what is kept is never more than the window")
	assert.True(t, strings.HasPrefix(got, "[… "), "what is cut is said: %q", got[:32])
	assert.True(t, strings.HasSuffix(got, line[4:]), "the window is the stream's tail")
	assert.True(t, utf8.ValidString(got), "a cut never splits a character")
}

func BenchmarkRowDraftObserveALongToolOutput(b *testing.B) {
	line := strings.Repeat("x", 255) + "\n"
	for _, deltas := range []int{4096, 32768} {
		b.Run(fmt.Sprintf("deltas=%d", deltas), func(b *testing.B) {
			benchmarkToolOutput(b, line, deltas)
		})
	}
}

func benchmarkToolOutput(
	b *testing.B,
	line string,
	deltas int,
) {
	b.Helper()
	for range b.N {
		observeToolOutput(NewDrafts(), line, deltas)
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*deltas), "ns/delta")
}

func observeToolOutput(
	drafts Drafts,
	line string,
	deltas int,
) {
	for range deltas {
		drafts.Observe(TestChat, TestRunner, delta.RowDraftDelta{
			TurnID: "T1", ID: "tool-1", Kind: delta.KindToolOutput, Text: line,
		})
	}
}
