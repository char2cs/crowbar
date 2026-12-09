package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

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
