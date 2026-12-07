package terminal

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os/exec"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/core/safego"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/profile"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
)

const (
	commandCols  = 80
	commandRows  = 24
	noScrollback = 0
)

func (e *Engine) birthTheme(
	ctx context.Context,
) session.Option {
	stored, ok, err := e.themes.Get(ctx)
	if err != nil {
		slog.Warn("terminal: host theme unavailable at birth", "err", err)
	}
	if !ok {
		return session.WithTheme(nil, nil)
	}
	return session.WithTheme(parseHexColor(stored.Background), parseHexColor(stored.Foreground))
}

func (e *Engine) admit() error {
	if e.reaps.admit() {
		return nil
	}
	return ErrShuttingDown
}

func (e *Engine) startReaper(
	ctx context.Context,
	ent *sessionEntry,
	s *session.Session,
) {
	go e.reap(context.WithoutCancel(ctx), ent, s)
}

func (e *Engine) reap(
	ctx context.Context,
	ent *sessionEntry,
	s *session.Session,
) {
	defer e.reaps.done()
	defer safego.Recover("terminal.reap")
	<-s.Done()
	ent.mu.Lock()
	var effects []func()
	if ent.state == stateLive && ent.sess.Load() == s {
		effects = e.endLocked(ctx, ent, stateExited, s.ExitCode())
	}
	ent.mu.Unlock()
	runEffects(effects)
}

func (e *Engine) spawnShell(
	ctx context.Context,
	id string,
	shell string,
	cwd string,
	profileID string,
) (
	*session.Session,
	error,
) {
	return session.New(
		e.renderer, id, shell, cwd, profileID, ptyEnv(), 0, 0, noScrollback, e.birthTheme(ctx),
	)
}

func (e *Engine) respawnShell(
	ctx context.Context,
	ent *sessionEntry,
	cwd string,
	notice []byte,
) (
	s *session.Session,
	err error,
) {
	s, err = session.NewRestored(
		e.renderer, ent.id, ent.shell, cwd, ent.profileID, ptyEnv(), ent.blob, e.birthTheme(ctx),
	)
	if err != nil {
		return nil, err
	}
	if len(notice) > 0 {
		s.InjectLocal(notice)
	}
	return s, nil
}

func (e *Engine) profileFor(
	ctx context.Context,
	profileID string,
) (
	profile.Profile,
	error,
) {
	if profileID == "" {
		return profile.Profile{}, nil
	}
	row, ok, err := e.profileReader.Get(ctx, profileID)
	if err != nil {
		return profile.Profile{}, err
	}
	if !ok {
		return profile.Profile{}, fmt.Errorf("%w: %s", ErrProfileNotFound, profileID)
	}
	return profile.Profile{
		Shell:            row.Shell,
		StartupDirectory: row.StartupDirectory,
		StartupCommands:  row.StartupCommands,
	}, nil
}

func (e *Engine) adopt(
	ctx context.Context,
	ent *sessionEntry,
	s *session.Session,
) {
	ent.sess.Store(s)
	e.register(ent)
	e.startReaper(ctx, ent, s)
	e.reaps.settle()
}

func (e *Engine) Create(
	ctx context.Context,
	owner Owner,
	cwd string,
	profileID string,
) (
	sessionID string,
	err error,
) {
	chosen, err := e.profileFor(ctx, profileID)
	if err != nil {
		return "", fmt.Errorf("terminal: create: %w", err)
	}
	resolved := profile.Resolve(chosen, cwd)
	if err := e.admit(); err != nil {
		return "", fmt.Errorf("terminal: create: %w", err)
	}
	sessionID = uuid.NewString()
	s, err := e.spawnShell(ctx, sessionID, resolved.Shell, resolved.CWD, profileID)
	if err != nil {
		e.reaps.abandon()
		return "", fmt.Errorf("terminal: create: %w", err)
	}
	e.adopt(ctx, &sessionEntry{
		id:        sessionID,
		owner:     owner,
		state:     stateLive,
		shell:     resolved.Shell,
		cwd:       resolved.CWD,
		profileID: profileID,
	}, s)
	runStartup(s, resolved.Startup)
	return sessionID, nil
}

func runStartup(
	s *session.Session,
	commands []string,
) {
	for _, command := range commands {
		if err := s.Write([]byte(command + "\n")); err != nil {
			slog.Warn("terminal: create: startup command not delivered", "session", s.ID(), "err", err)
			return
		}
	}
}

func (e *Engine) CreateCommand(
	ctx context.Context,
	spaceID string,
	cwd string,
	argv []string,
	env []string,
	onExit func(code int, screen string),
) (
	sessionID string,
	err error,
) {
	if err := e.admit(); err != nil {
		return "", err
	}
	sessionID = uuid.NewString()
	s, err := session.NewCommand(
		e.renderer, sessionID, argv, cwd, withTerminalDefaults(env),
		commandCols, commandRows, noScrollback, e.birthTheme(ctx),
	)
	if err != nil {
		e.reaps.abandon()
		return "", commandFailure(argv, err)
	}
	e.adopt(ctx, &sessionEntry{
		id:      sessionID,
		owner:   Owner{SpaceID: spaceID},
		command: true,
		state:   stateLive,
		shell:   s.Shell(),
		cwd:     cwd,
		onExit:  onExit,
	}, s)
	return sessionID, nil
}

func commandFailure(
	argv []string,
	err error,
) error {
	if errors.Is(err, exec.ErrNotFound) {
		return fmt.Errorf("%w: %s", ErrCommandNotFound, argv[0])
	}
	return fmt.Errorf("terminal: create command: %w", err)
}
