package brush

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake"
)

func aBrush(
	out *strings.Builder,
	cuts *fake.Pieces,
) *Brush {
	return New(func(text string) { out.WriteString(text) }, cuts)
}

func TestBrushPaintsAFrameInOneStrokeUnlessItIsToBeCut(t *testing.T) {
	var out strings.Builder
	painting := aBrush(&out, nil)

	painting.Paint("a whole frame")

	require.Equal(t, "a whole frame", out.String())
}

func TestBrushHoldsEachPieceUntilTheTerminalHasTakenTheOneBefore(t *testing.T) {
	var out strings.Builder
	painting := aBrush(&out, &fake.Pieces{Cuts: 9})
	painting.Answer()

	painting.Paint("ab\x1b[2Kc")
	settled := painting.Settle()

	for _, want := range []string{"a", "b", "\x1b[2K", "c"} {
		require.Equal(t, want+StatusQuery, out.String(), "no question fits into an open sequence")
		require.Empty(t, settled)
		out.Reset()
		painting.Answer()
	}
	<-settled
}

func TestBrushFinishesOnceNobodyAnswersAnyMore(t *testing.T) {
	var out strings.Builder
	painting := aBrush(&out, &fake.Pieces{Cuts: 1})
	painting.Paint("ab")

	painting.End()

	<-painting.Settle()
	require.Equal(t, "a"+StatusQuery+"b"+StatusQuery, out.String())
}

func TestBrushDrawsAFrameAgainAndAgainUntilAnotherIsPainted(t *testing.T) {
	var out strings.Builder
	painting := aBrush(&out, &fake.Pieces{Redraws: true})
	painting.Redraw("busy")
	for range 3 {
		require.Equal(t, "busy"+StatusQuery, out.String())
		out.Reset()
		painting.Answer()
	}
	out.Reset()

	painting.Paint("idle")
	require.Empty(t, out.String(), "the frame before is not taken yet")
	painting.Answer()

	require.Equal(t, "idle", out.String())
	painting.Answer()
	require.Equal(t, "idle", out.String())
}

func TestBrushDrawsAFrameOnceIfItsScriptDoesNotAskForMore(t *testing.T) {
	var out strings.Builder
	painting := aBrush(&out, nil)

	painting.Redraw("busy")
	painting.Answer()

	require.Equal(t, "busy", out.String())
}
