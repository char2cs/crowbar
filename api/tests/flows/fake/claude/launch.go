package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

var (
	ErrNoConversation = errors.New("no conversation found")
	ErrLaunchRefused  = errors.New("launch refused")
)

type Launch struct {
	Session *Session
	Input   *Input
	Resumed bool
	Prompt  string
	Typing  *script.Composer
}

func OpenLaunch(
	env Environment,
	invocation Invocation,
	screen *Screen,
) (
	launch Launch,
	err error,
) {
	selected, err := script.FromEnv(env.Lookup)
	if err != nil {
		return Launch{}, err
	}
	if selected.Refuses(invocation.Prompt) {
		return Launch{}, fmt.Errorf("open launch: %q: %w", invocation.Prompt, ErrLaunchRefused)
	}
	scriptPath, _ := env.Lookup(script.EnvScript)
	home, err := OpenHome(env.Lookup, scriptPath)
	if err != nil {
		return Launch{}, err
	}
	hooks, err := LoadHooks(invocation.Settings)
	if err != nil {
		return Launch{}, err
	}
	servers, err := LoadMCPConfig(invocation.MCPConfig)
	if err != nil {
		return Launch{}, err
	}
	if invocation.Resume != "" && !home.Resumable(env.Cwd, invocation.Resume) {
		return Launch{}, fmt.Errorf("%w: %s", ErrNoConversation, invocation.Resume)
	}
	input, err := openInput(env, selected, screen)
	if err != nil {
		return Launch{}, err
	}
	id := sessionID(invocation)
	if err = home.RecordLaunch(id, env.Args, env.Cwd, os.Getpid()); err != nil {
		return Launch{}, err
	}
	session := NewSession(SessionConfig{
		ID:      id,
		Cwd:     env.Cwd,
		Home:    home,
		Script:  selected,
		Emitter: NewEmitter(hooks, screen),
		Screen:  screen,
		Sleeper: env.Sleeper,
		Input:   input,
		MCP:     NewMCPClient(servers),
	})
	return Launch{Session: session, Input: input, Resumed: invocation.Resume != "", Prompt: invocation.Prompt, Typing: selected.Composer}, nil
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

func openInput(
	env Environment,
	selected script.Script,
	screen *Screen,
) (
	*Input,
	error,
) {
	if selected.Composer == nil {
		return NewInput(env.Stdin), nil
	}
	if err := enterRawMode(env.Stdin); err != nil {
		return nil, err
	}
	screen.UseRawLines()
	return NewComposerInput(env.Stdin), nil
}
