package termwait_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/provider"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
)

type verdictCase struct {
	name     string
	steps    []func(*termWorld)
	waiting  bool
	wantKind string
}

func (tc verdictCase) check(
	t *testing.T,
) {
	w := newTermWorld(t)
	for _, step := range tc.steps {
		step(w)
	}

	w.sweep()

	got := w.wait.Wait(threadID)
	assert.Equal(t, tc.waiting, got.Waiting)
	assert.Equal(t, tc.wantKind, got.Kind)
}

func TestTermwaitSweepVerdicts(t *testing.T) {
	trust := terminal.WaitTrust
	cases := []verdictCase{
		{"a busy chat behind a recognised dialog", []func(*termWorld){(*termWorld).busy, (*termWorld).showTrust}, true, trust},
		{"an idle chat behind a recognised dialog", []func(*termWorld){(*termWorld).showTrust}, true, trust},
		{"a dialog no kind names", []func(*termWorld){(*termWorld).showMystery}, true, ""},
		{"a busy chat with no dialog", []func(*termWorld){(*termWorld).busy}, false, ""},
		{"an idle chat with a question already asked", []func(*termWorld){(*termWorld).choicePending, (*termWorld).showTrust}, false, ""},
		{"a busy chat with a question already asked", []func(*termWorld){(*termWorld).busy, (*termWorld).choicePending, (*termWorld).showTrust}, false, ""},
		{"a provider with no screens", []func(*termWorld){(*termWorld).unknownProvider, (*termWorld).showTrust}, false, ""},
		{"a runner with no terminal", []func(*termWorld){(*termWorld).noTerminal, (*termWorld).showTrust}, false, ""},
		{"a runner that names no chat", []func(*termWorld){(*termWorld).noChat, (*termWorld).showTrust}, false, ""},
		{"a chat with no live runner", []func(*termWorld){(*termWorld).noRunner, (*termWorld).showTrust}, false, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

func TestTermwaitSweepPublishesOnlyOnChange(t *testing.T) {
	w := newTermWorld(t)
	w.showTrust()

	w.sweep()
	w.sweep()
	assert.Len(t, w.publications(), 1)

	w.showIdle()
	w.sweep()

	published := w.publications()
	require.Len(t, published, 2)
	assert.False(t, published[1].wait.Waiting)
}

type departureCase struct {
	name      string
	show      func(*termWorld)
	wantFresh int
}

func (tc departureCase) check(
	t *testing.T,
) {
	w := newTermWorld(t)
	tc.show(w)
	w.sweep()
	before := len(w.publications())

	w.noRunner()
	w.sweep()

	assert.Equal(t, terminal.Wait{}, w.wait.Wait(threadID))
	assert.Equal(t, tc.wantFresh, len(w.publications())-before)
}

func TestTermwaitSweepClearsTheVerdictOfAChatWhoseRunnerIsGone(t *testing.T) {
	cases := []departureCase{
		{"a chat that was waiting", (*termWorld).showTrust, 1},
		{"a chat that was not waiting", (*termWorld).showIdle, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

func TestTermwaitSweepDoesNotRenderAnUnmovedScreenTwice(t *testing.T) {
	w := newTermWorld(t)
	w.sweep()
	rendered := w.screens.renderCount()

	w.sweep()

	assert.Equal(t, rendered, w.screens.renderCount())
}

func TestTermwaitSweepKeepsTheVerdictThroughARepaintOfTheSameText(t *testing.T) {
	w := newTermWorld(t)
	w.showTrust()
	w.sweep()

	w.screens.repaint(termSession)
	w.sweep()

	assert.True(t, w.wait.Wait(threadID).Waiting)
	assert.Len(t, w.publications(), 1)
}

func TestTermwaitSweepRereadsTheScreenOfAReplacedRunner(t *testing.T) {
	w := newTermWorld(t)
	w.showTrust()
	w.sweep()

	w.screens.set(otherSession, idleText)
	w.runners.set(w.runner(otherSession))
	w.sweep()

	assert.False(t, w.wait.Wait(threadID).Waiting)
}

func TestTermwaitSweepHandsEndedTurnsToTheNoticeCallback(t *testing.T) {
	w := newTermWorld(t)
	w.busy()
	w.showLimit()

	w.sweep()

	assert.Equal(t, []provider.TerminalNotice{{Kind: provider.TerminalNoticeUsageLimit, EndsTurn: true}}, w.endings())
}

type endingCase struct {
	name  string
	steps []func(*termWorld)
	want  int
}

func (tc endingCase) check(
	t *testing.T,
) {
	w := newTermWorld(t)
	for _, step := range tc.steps {
		step(w)
	}

	w.sweep()

	assert.Len(t, w.endings(), tc.want)
}

func TestTermwaitEvaluateEndsATurnOnlyForARealNotice(t *testing.T) {
	cases := []endingCase{
		{"a notice over a running turn", []func(*termWorld){(*termWorld).busy, (*termWorld).showLimit}, 1},
		{"a notice over a prompt still awaiting its turn", []func(*termWorld){(*termWorld).awaitingPrompt, (*termWorld).showLimit}, 1},
		{"a notice over an idle chat", []func(*termWorld){(*termWorld).showLimit}, 0},
		{"a notice that does not end turns", []func(*termWorld){(*termWorld).busy, (*termWorld).showBanner}, 0},
		{"a notice while a question is open", []func(*termWorld){(*termWorld).busy, (*termWorld).choicePending, (*termWorld).showLimit}, 0},
		{"a provider with no screens", []func(*termWorld){(*termWorld).busy, (*termWorld).unknownProvider, (*termWorld).showLimit}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

func TestTermwaitEvaluateReportsAStayingNoticeOnce(t *testing.T) {
	w := newTermWorld(t)
	w.busy()
	w.showLimit()

	w.sweep()
	w.sweep()
	w.screens.repaint(termSession)
	w.sweep()

	assert.Len(t, w.endings(), 1)
}

func TestTermwaitEvaluateReportsANoticeAgainOnceItScrolledAway(t *testing.T) {
	w := newTermWorld(t)
	w.busy()
	w.showLimit()
	w.sweep()

	w.showIdle()
	w.sweep()
	w.showLimit()
	w.sweep()

	assert.Len(t, w.endings(), 2)
}

func TestTermwaitEvaluateReportsANoticeAgainOnAReplacedRunnersScreen(t *testing.T) {
	w := newTermWorld(t)
	w.busy()
	w.showLimit()
	w.sweep()

	w.replaceRunner()
	w.sweep()

	assert.Len(t, w.endings(), 2)
}
