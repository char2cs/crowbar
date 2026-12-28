package main

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/emission"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/host"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/mcp"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/rpc"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/session"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/setting"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/terminal"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/tests/flows/fake"
)

var (
	ErrNoConversation = errors.New("no conversation found")
	ErrLaunchRefused  = errors.New("launch refused")
)

type Launch struct {
	Session *session.Session
	Input   *terminal.Input
	Resumed bool
	Prompt  string
	Line    *terminal.InputLine
	Dialog  string
	Heard   func(line string) error
	Refused error
	Ready   func() error
}

func OpenLaunch(
	env host.Environment,
	invocation Invocation,
	screen *terminal.Screen,
	started time.Time,
) (
	launch Launch,
	err error,
) {
	selected, err := fake.FromEnv(env.Lookup)
	if err != nil {
		return Launch{}, err
	}
	scriptPath, _ := env.Lookup(fake.EnvScript)
	home, err := host.OpenHome(env.Lookup, scriptPath)
	if err != nil {
		return Launch{}, err
	}
	hooks, err := setting.LoadHooks(invocation.Settings)
	if err != nil {
		return Launch{}, err
	}
	servers, err := rpc.LoadMCPConfig(invocation.MCPConfig)
	if err != nil {
		return Launch{}, err
	}
	id := sessionID(invocation)
	if err = home.RecordLaunch(id, env.Args, env.Cwd, os.Getpid(), started); err != nil {
		return Launch{}, err
	}
	if invocation.Resume != "" && !home.Resumable(env.Cwd, invocation.Resume) {
		return Launch{Dialog: selected.RefusalDialog}, fmt.Errorf("%w: %s", ErrNoConversation, invocation.Resume)
	}
	line := openLine(selected, screen)
	input, err := openInput(env, line, screen)
	if err != nil {
		return Launch{}, err
	}
	running := session.NewSession(emission.SessionConfig{
		ID:      id,
		Cwd:     env.Cwd,
		Home:    home,
		Script:  selected,
		Emitter: emission.NewEmitter(hooks, screen),
		Screen:  screen,
		Sleeper: env.Sleeper,
		Input:   input,
		Line:    line,
		MCP:     mcp.NewMCPClient(servers),
	})
	heard := func(line string) error { return home.RecordInput(id, line, time.Now()) }
	ready := func() error { return home.RecordReady(id, time.Now()) }
	launch = Launch{Session: running, Input: input, Resumed: invocation.Resume != "", Prompt: invocation.Prompt, Line: line, Heard: heard, Ready: ready}
	if selected.Refuses(invocation.Prompt) {
		launch.Refused = fmt.Errorf("open launch: %q: %w", invocation.Prompt, ErrLaunchRefused)
	}
	return launch, nil
}

func sessionID(
	invocation Invocation,
) string {
	if invocation.Resume != "" {
		return invocation.Resume
	}
	if invocation.SessionID != "" {
		return invocation.SessionID
	}
	return uuid.NewString()
}

func openLine(
	selected fake.Script,
	screen *terminal.Screen,
) *terminal.InputLine {
	if selected.Composer == nil {
		return nil
	}
	return terminal.NewInputLine(screen, *selected.Composer)
}

func openInput(
	env host.Environment,
	line *terminal.InputLine,
	screen *terminal.Screen,
) (
	*terminal.Input,
	error,
) {
	if line == nil {
		return terminal.NewInput(env.Stdin), nil
	}
	if err := terminal.EnterRawMode(env.Stdin); err != nil {
		return nil, err
	}
	screen.UseRawLines()
	return terminal.NewComposerInput(env.Stdin, line), nil
}
