package terminal

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake"
	"github.com/char2cs/crowbar/api/tests/flows/fake/utter"
)

func TestInputLineShowsWhatIsTypedUntilItIsTaken(t *testing.T) {
	const box = "\r\x1b[2K❯\u00a0"
	tests := []struct {
		name  string
		typed string
		want  string
	}{
		{name: "short text", typed: "hello", want: box + "hello"},
		{name: "several lines are folded", typed: "one\ntwo", want: box + foldedPaste},
		{name: "long text is folded", typed: strings.Repeat("a", 61), want: box + foldedPaste},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			line := NewInputLine(NewScreen(&out), fake.Composer{})
			line.Type(tc.typed)
			require.Equal(t, tc.want, out.String())
			line.Leave(utter.Draft{Text: "half"})
			require.Equal(t, tc.want, out.String(), "nothing changed on the line")
			taken, ok := line.Enter()
			require.True(t, ok)
			require.Equal(t, tc.typed, taken)
			require.Equal(t, tc.want+box+"half", out.String())
		})
	}
}

func TestInputLineSaysItWorksUntilItRests(t *testing.T) {
	always := ""
	var out strings.Builder
	line := NewInputLine(NewScreen(&out), fake.Composer{AnnouncesOn: &always})
	line.Work()
	require.Contains(t, out.String(), workingFooter)
	out.Reset()
	line.Rest()
	require.NotContains(t, out.String(), workingFooter)
	out.Reset()
	line.Rest()
	require.Empty(t, out.String())
}

type writes []string

func (w *writes) Write(
	data []byte,
) (
	int,
	error,
) {
	*w = append(*w, string(data))
	return len(data), nil
}

func TestInputLineIsPaintedInOneStroke(t *testing.T) {
	always := ""
	var strokes writes
	line := NewInputLine(NewScreen(&strokes), fake.Composer{Ghost: "run", AnnouncesOn: &always})

	line.Leave(utter.Draft{})
	line.Leave(utter.Draft{})

	require.Len(t, strokes, 1)
}

func TestInputLineSettleStopsWithItsContext(t *testing.T) {
	var out strings.Builder
	line := NewInputLine(NewScreen(&out), fake.Composer{})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	require.ErrorIs(t, line.Settle(ctx), context.Canceled)
	require.Equal(t, StatusQuery, out.String())
}

func TestInputLineSettlingAnswersEachQuestionInTurn(t *testing.T) {
	var asked settling
	asked.answer()
	first, second := asked.ask(), asked.ask()

	asked.answer()

	<-first
	select {
	case <-second:
		require.Fail(t, "the report of the first question answered the second")
	default:
	}
	asked.answer()
	<-second
}
