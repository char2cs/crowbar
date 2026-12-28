package inputline_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed/internal/inputline"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	terminalport "github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

const (
	sessionID = "pty-1"
	dialog    = "Esc to cancel"
	prefix    = "> "
	impatient = time.Millisecond
)

type cli struct {
	terminalport.Host
	screens []terminal.ScreenState
	onEnter []terminal.ScreenState
	keys    []string
	broken  error
}

func (c *cli) Write(
	_ context.Context,
	_ string,
	data []byte,
) error {
	c.keys = append(c.keys, string(data))
	c.screens = c.onEnter
	return c.broken
}

func (c *cli) await(
	ctx context.Context,
	_ string,
	ready func(terminal.ScreenState) bool,
) error {
	for _, screen := range c.screens {
		if ready(screen) {
			return nil
		}
	}
	<-ctx.Done()
	return context.Cause(ctx)
}

func (c *cli) line(
	patience time.Duration,
) inputline.Line {
	return inputline.New(inputline.Deps{
		Await:    c.await,
		Terminal: c,
		Free:     empty,
		Drafted:  drafted,
		Covered:  hasDialog,
		Submit:   func(*mapping.AliasDescriptor) []byte { return []byte("\r") },
		Patience: patience,
	})
}

func empty(
	_ *mapping.AliasDescriptor,
	screen terminal.ScreenState,
) bool {
	return screen.Text == prefix
}

func drafted(
	_ *mapping.AliasDescriptor,
	screen terminal.ScreenState,
) bool {
	return strings.HasPrefix(screen.Text, prefix) && screen.Text != prefix
}

func hasDialog(
	_ *mapping.AliasDescriptor,
	screen terminal.ScreenState,
) bool {
	return screen.Text == dialog
}

func showing(
	text string,
) terminal.ScreenState {
	return terminal.ScreenState{Text: prefix + text}
}

func covered(
	text string,
) terminal.ScreenState {
	return terminal.ScreenState{Text: text}
}

func TestFree_WaitsForAnEmptyLineAndRefusesOneThatIsNotOurs(t *testing.T) {
	cases := []struct {
		name    string
		screens []terminal.ScreenState
		want    error
	}{
		{"empty", []terminal.ScreenState{showing("")}, nil},
		{"empty after a repaint", []terminal.ScreenState{covered("half a frame"), showing("")}, nil},
		{"a draft", []terminal.ScreenState{showing("half a thought"), showing("")}, submission.ErrNotTypeable},
		{"a dialog", []terminal.ScreenState{covered(dialog), showing("")}, submission.ErrNotTypeable},
		{"never shown", []terminal.ScreenState{covered("something else")}, submission.ErrNotTypeable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := &cli{screens: tc.screens}

			err := c.line(impatient).Free(t.Context(), sessionID, &mapping.AliasDescriptor{})

			require.ErrorIs(t, err, tc.want)
			assert.Empty(t, c.keys)
		})
	}
}

func TestFree_EndsWithTheRequest(t *testing.T) {
	stopped := errors.New("stopped")
	ctx, stop := context.WithCancelCause(t.Context())
	stop(stopped)

	err := (&cli{}).line(time.Hour).Free(ctx, sessionID, &mapping.AliasDescriptor{})

	require.ErrorIs(t, err, stopped)
}

func TestSubmit_PressesEnterOnlyOnceTheTextShowsAndWaitsUntilItIsTaken(t *testing.T) {
	gone := errors.New("gone")
	cases := []struct {
		name string
		cli  cli
		keys []string
		fail bool
	}{
		{"taken", cli{screens: []terminal.ScreenState{showing(""), showing("hello")}, onEnter: []terminal.ScreenState{showing("hello"), showing("")}}, []string{"\r"}, false},
		{"taken by a command that opens a dialog", cli{screens: []terminal.ScreenState{showing("/x")}, onEnter: []terminal.ScreenState{covered(dialog)}}, []string{"\r"}, false},
		{"taken by a command that opens an unknown screen", cli{screens: []terminal.ScreenState{showing("/x")}, onEnter: []terminal.ScreenState{covered("a screen")}}, []string{"\r"}, false},
		{"a dialog opened first", cli{screens: []terminal.ScreenState{showing(""), covered(dialog)}}, nil, true},
		{"the text never shows", cli{screens: []terminal.ScreenState{showing("")}}, nil, true},
		{"the text stays", cli{screens: []terminal.ScreenState{showing("hello")}, onEnter: []terminal.ScreenState{showing("hello")}}, []string{"\r"}, true},
		{"the terminal is gone", cli{screens: []terminal.ScreenState{showing("hello")}, broken: gone}, []string{"\r"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.cli.line(impatient).Submit(t.Context(), sessionID, &mapping.AliasDescriptor{})

			assert.Equal(t, tc.fail, err != nil, "%v", err)
			assert.Equal(t, tc.keys, tc.cli.keys)
		})
	}
}

func TestSubmit_FinishesWhatWasPastedEvenIfTheClientLeaves(t *testing.T) {
	ctx, leave := context.WithCancel(t.Context())
	leave()
	c := &cli{screens: []terminal.ScreenState{showing("hello")}, onEnter: []terminal.ScreenState{showing("")}}

	require.NoError(t, c.line(time.Hour).Submit(ctx, sessionID, &mapping.AliasDescriptor{}))

	assert.Equal(t, []string{"\r"}, c.keys)
}
