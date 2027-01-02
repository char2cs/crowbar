package feed_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

func TestRegression_FeedSubscribeWindowCarriesWhatIsOpenFromBeforeIt(t *testing.T) {
	rows := []ledger.Row{
		rowAt(t, 1, ledger.KindTurnStarted, session.TurnStarted{}),
		rowAt(t, 2, ledger.KindShell, map[string]any{"shellId": "x", "phase": "start"}),
		rowAt(t, 3, ledger.KindMarker, map[string]any{}),
		rowAt(t, 4, ledger.KindMarker, map[string]any{}),
	}
	feed, led, _ := NewFeed(rows)
	led.StubbedWindow = 3

	out, err := feed.Subscribe(t.Context(), "t1", -1, 5000)
	require.NoError(t, err)
	frames := Take(t, out, 4)

	assert.Equal(t, []int64{1, 2, 4}, SeqsOf(frames), "the turn and the shell it still runs, then the window")
	assert.Equal(t, int64(3), frames[0].From)
	assert.Equal(t, frame.Ready, frames[3].Type)
}

func TestRegression_FeedSubscribeCarriesNoMoreThanAPage(t *testing.T) {
	step := map[string]any{"op": "upsert", "items": []map[string]any{{"id": "1", "text": strings.Repeat("x", 400)}}}
	rows := []ledger.Row{rowAt(t, 1, ledger.KindTurnStarted, session.TurnStarted{})}
	for seq := int64(2); seq <= 1000; seq++ {
		rows = append(rows, rowAt(t, seq, ledger.Kind("plan"), step))
	}
	feed, led, _ := NewFeed(rows)
	led.StubbedWindow = 999

	out, err := feed.Subscribe(t.Context(), "t1", -1, 5000)
	require.NoError(t, err)

	sent := 0
	for one := range out {
		if one.Type == frame.Ready {
			break
		}
		sent++
	}
	assert.Less(t, sent, 13)
}

func TestRegression_FeedSubscribeAfterALongGapOpensANewWindow(t *testing.T) {
	tests := []struct {
		name     string
		window   int64
		wantFrom int64
		want     []int64
	}{
		{"what was missed fits a page", 2, 0, []int64{5, 6, 7, 8, 9}},
		{"more was missed than a page holds", 7, 7, []int64{8, 9}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			feed, led, _ := NewFeed(SeqRows(1, 9))
			led.StubbedWindow = tc.window

			out, err := feed.Subscribe(t.Context(), "t1", 4, 5000)
			require.NoError(t, err)
			frames := Take(t, out, len(tc.want)+1)

			assert.Equal(t, tc.want, SeqsOf(frames))
			assert.Equal(t, tc.wantFrom, frames[0].From)
			assert.Equal(t, frame.Ready, frames[len(tc.want)].Type)
		})
	}
}
