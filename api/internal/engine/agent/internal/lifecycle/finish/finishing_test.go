package finish_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/charmbracelet/x/vt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/finish"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelterminal "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
	themerow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/store/theme"
)

var errDown = errors.New("down")

type handedLedger struct {
	ledgerport.Ledger
	joined  bool
	typedTo string
	err     error
}

func (l handedLedger) State(
	context.Context,
	string,
) (
	st ledger.State,
	err error,
) {
	if !l.joined && l.typedTo == "" {
		return ledger.State{}, l.err
	}
	message, err := ledgerrow.NewRow(ledgerrow.KindUserMessage, "U-1", "", ledgerprompt.UserMessage{
		RequestID: "r1", Text: "next", Origin: ledgerprompt.OriginCrowbar, Delivery: ledgerprompt.DeliveryType, RunnerID: l.typedTo,
	})
	if err != nil || !l.joined {
		return ledger.Fold("t1", []ledgerrow.Row{message}), err
	}
	settled, err := ledgerrow.NewRow(ledgerrow.KindPromptSettled, "", "", ledgerprompt.Settled{RequestID: "r1", Consumed: true, Reason: ledgerprompt.ReasonJoinedTurn})
	return ledger.Fold("t1", []ledgerrow.Row{message, settled}), err
}

type shippedDescriptors struct {
	err  error
	only *descriptor.Descriptor
}

func (s shippedDescriptors) Get(
	context.Context,
	string,
) (
	*descriptor.Descriptor,
	error,
) {
	if s.only != nil {
		return s.only, nil
	}
	return &descriptor.Descriptor{}, s.err
}

type screens struct {
	working bool
	err     error
	awaited *int
}

func (s screens) AtWork(
	*descriptor.Descriptor,
	string,
) bool {
	return s.working
}

func (s screens) AwaitRest(
	context.Context,
	*descriptor.Descriptor,
	string,
) error {
	*s.awaited++
	return s.err
}

func only(
	runner model.Runner,
) func(string) (
	model.Runner,
	bool,
) {
	return func(string) (
		model.Runner,
		bool,
	) {
		return runner, runner.ID != ""
	}
}

func TestFinish_WaitsOnlyForACLIThatWasHandedSomething(t *testing.T) {
	inTerminal := model.Runner{ID: "r1", TerminalSession: "s1"}
	tests := []struct {
		name    string
		ledger  handedLedger
		runner  model.Runner
		lookup  error
		screen  error
		owed    bool
		awaited int
		wantErr error
	}{
		{name: "handed a message", ledger: handedLedger{joined: true}, runner: inTerminal, owed: true, awaited: 1},
		{name: "typed a message it has not told of yet", ledger: handedLedger{typedTo: "r1"}, runner: inTerminal, owed: true, awaited: 1},
		{name: "a message typed to the CLI before it", ledger: handedLedger{typedTo: "r0"}, runner: inTerminal},
		{name: "handed nothing", runner: inTerminal},
		{name: "no CLI in a terminal", ledger: handedLedger{joined: true}},
		{name: "the CLI ends meanwhile", ledger: handedLedger{joined: true}, runner: inTerminal, screen: terminal.ErrSessionNotFound, owed: true, awaited: 1},
		{name: "the wait is stopped", ledger: handedLedger{joined: true}, runner: inTerminal, screen: context.Canceled, owed: true, awaited: 1, wantErr: context.Canceled},
		{name: "an unreadable ledger", ledger: handedLedger{err: errDown}, runner: inTerminal, wantErr: errDown},
		{name: "an unknown provider", ledger: handedLedger{joined: true}, runner: inTerminal, lookup: errDown, wantErr: errDown},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			awaited := 0
			finished := finish.New(tc.ledger, only(tc.runner), shippedDescriptors{err: tc.lookup}, screens{working: true, err: tc.screen, awaited: &awaited})

			assert.Equal(t, tc.owed, finished.Owed(t.Context(), "t1"))
			require.ErrorIs(t, finished.Await(t.Context(), "t1"), tc.wantErr)
			assert.Equal(t, tc.awaited, awaited)
		})
	}
}

type noThemes struct{}

func (noThemes) Get(
	context.Context,
) (
	themerow.Row,
	bool,
	error,
) {
	return themerow.Row{}, false, nil
}

func (noThemes) Set(
	context.Context,
	themerow.Row,
) error {
	return nil
}

type drawingCLI struct {
	engine  *workbench.Engine
	session string
	shadow  *vt.Emulator
	drawn   []byte
	rows    []string
	input   int
}

func newDrawingCLI(
	t *testing.T,
) (cli *drawingCLI) {
	t.Helper()
	recorded, err := os.ReadFile(filepath.Join("..", "..", "prompt", "testdata", "claude-composer-midturn-80x24-2.1.325.screen"))
	require.NoError(t, err)
	rows := strings.Split(string(recorded), "\n")
	engine := workbench.New(nil, noThemes{}, workbench.Options{Clock: time.Now, Ticks: make(chan time.Time), Home: t.TempDir()})
	t.Cleanup(func() { engine.Shutdown(context.WithoutCancel(t.Context())) })
	session, err := engine.CreateCommand(
		t.Context(), terminal.Owner{SpaceID: "s1"}, t.TempDir(),
		[]string{"/bin/sh", "-c", "stty raw -echo; printf ready; exec cat"}, os.Environ(), nil,
	)
	require.NoError(t, err)
	require.NoError(t, engine.Resize(t.Context(), session, 80, 24))
	cli = &drawingCLI{engine: engine, session: session, shadow: vt.NewEmulator(80, 24), rows: rows, input: 20}
	require.NoError(t, engine.AwaitScreen(t.Context(), session, func(shown modelterminal.ScreenState) bool {
		return strings.Contains(shown.Text, "ready")
	}))
	return cli
}

func (c *drawingCLI) frame(
	job string,
	activity string,
	footer string,
) string {
	const activityRow = 16
	rows := append([]string{}, c.rows...)
	rows[1], rows[activityRow], rows[len(rows)-1] = "⏺ "+job, activity, "  ⏵⏵ auto mode on"+footer
	below := len(rows) - 1 - c.input
	erased := strings.Repeat("\x1b[2K\x1b[1A", len(rows)-1) + "\x1b[2K\r"
	return fmt.Sprintf("\x1b[%dB%s%s\x1b[%dA\r\x1b[2C", below, erased, strings.Join(rows, "\r\n"), below)
}

func (c *drawingCLI) shows(
	shown modelterminal.ScreenState,
) bool {
	at := c.shadow.CursorPosition()
	if shown.CursorRow != at.Y || shown.CursorCol != at.X {
		return false
	}
	for y, row := range strings.Split(shown.Text, "\n") {
		var want strings.Builder
		for x := range c.shadow.Width() {
			want.WriteString(c.shadow.CellAt(x, y).String())
		}
		if strings.TrimRight(want.String(), " ") != row {
			return false
		}
	}
	return true
}

func (c *drawingCLI) draw(
	t *testing.T,
	piece string,
) {
	t.Helper()
	open := regexp.MustCompile(`\x1b(\[[0-9;?]*)?$`)
	c.drawn = append(c.drawn, piece...)
	_, err := c.shadow.WriteString(piece)
	require.NoError(t, err)
	require.NoError(t, c.engine.Write(t.Context(), c.session, []byte(piece)))
	if open.Match(c.drawn) || !utf8.Valid(c.drawn) {
		return
	}
	c.drawn = nil
	require.NoError(t, c.engine.AwaitScreen(t.Context(), c.session, c.shows))
}

func TestRegression_ACLIAtWorkIsNotTakenForOneAtRestWhereverItsRedrawIsCut(t *testing.T) {
	signs := map[string]struct{ activity, footer string }{
		"its footer":                    {"", " · esc to interrupt"},
		"its activity, the footer cut":  {"✳ Billowing… (8s · ↓ 124 tokens)", " (shift+tab to cycle) · PR #318 · 1 shell · 2 files · ←…"},
		"the beginning of a cut footer": {"", " (shift+tab to cycle) · PR #318 · 1 shell · 2 files · es…"},
	}
	for name, sign := range signs {
		t.Run(name, func(t *testing.T) { requireWorkSeenThroughCuts(t, sign.activity, sign.footer) })
	}
}

func requireWorkSeenThroughCuts(
	t *testing.T,
	activity string,
	working string,
) {
	t.Helper()
	shipped, err := descriptor.New("").Get(t.Context(), "claude", nil)
	require.NoError(t, err)
	cli := newDrawingCLI(t)
	cli.draw(t, "\x1b[2J\x1b[H\x1b[20B"+cli.frame("job 0", activity, working))
	finished := finish.New(
		handedLedger{joined: true}, only(model.Runner{ID: "r1", TerminalSession: cli.session}),
		shippedDescriptors{only: shipped}, typed.NewScreens(cli.engine),
	)
	rested := make(chan error, 1)
	go func() { rested <- finished.Await(t.Context(), "t1") }()
	drawInPieces := func(pieces ...string) {
		for _, piece := range pieces {
			cli.draw(t, piece)
			require.True(t, finished.Owed(t.Context(), "t1"), "after %q", piece[max(0, len(piece)-20):])
			require.Empty(t, rested)
		}
	}
	for cut := 1; cut < len(cli.frame("job 0000", activity, working)); cut++ {
		redraw := cli.frame(fmt.Sprintf("job %04d", cut), activity, working)
		drawInPieces(redraw[:cut], redraw[cut:])
	}
	const read = 1024
	coloured := strings.Repeat("\x1b[1m\x1b[0m", 3*read)
	redraw := cli.frame("the last job", activity, working)
	redraw = coloured[:3*read-len(redraw)-(3*read-len(redraw))%8] + redraw
	drawInPieces(redraw[:read], redraw[read:2*read], redraw[2*read:])

	cli.draw(t, cli.frame("done", "✻ Cogitated for 17s · done 10:30 PM", ""))

	require.NoError(t, <-rested)
	assert.False(t, finished.Owed(t.Context(), "t1"))
}
