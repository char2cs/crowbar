package birth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os/exec"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/entry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/env"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/persist"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/profile"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/reap"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/registry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/render"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
)

const (
	commandCols  = 80
	commandRows  = 24
	noScrollback = 0
)

type Birth struct {
	reg         *registry.Registry
	life        *lifecycle.Lifecycle
	store       *persist.Persister
	reaps       *reap.Tracker
	renderer    render.Renderer
	themes      Themes
	profiles    Profiles
	maxSessions int
}

func New(
	reg *registry.Registry,
	life *lifecycle.Lifecycle,
	store *persist.Persister,
	reaps *reap.Tracker,
	renderer render.Renderer,
	themes Themes,
	profiles Profiles,
	maxSessions int,
) *Birth {
	return &Birth{
		reg:         reg,
		life:        life,
		store:       store,
		reaps:       reaps,
		renderer:    renderer,
		themes:      themes,
		profiles:    profiles,
		maxSessions: maxSessions,
	}
}

func (b *Birth) adopt(
	ctx context.Context,
	ent *entry.Entry,
	s *session.Session,
) {
	ent.Sess.Store(s)
	b.reg.Register(ent)
	b.life.Watch(ctx, ent, s)
	b.reaps.Settle()
}

func (b *Birth) Create(
	ctx context.Context,
	owner entry.Owner,
	cwd string,
	profileID string,
) (
	sessionID string,
	err error,
) {
	chosen, err := b.profileFor(ctx, profileID)
	if err != nil {
		return "", fmt.Errorf("terminal: create: %w", err)
	}
	resolved := profile.Resolve(chosen, cwd)
	if err := b.reaps.Admit(); err != nil {
		return "", fmt.Errorf("terminal: create: %w", err)
	}
	sessionID = uuid.NewString()
	s, err := session.New(
		b.renderer, sessionID, resolved.Shell, resolved.CWD, profileID, env.Pty(), 0, 0, noScrollback, b.birthTheme(ctx),
	)
	if err != nil {
		b.reaps.Abandon()
		return "", fmt.Errorf("terminal: create: %w", err)
	}
	b.adopt(ctx, &entry.Entry{
		ID:        sessionID,
		Owner:     owner,
		State:     entry.Live,
		Shell:     resolved.Shell,
		CWD:       resolved.CWD,
		ProfileID: profileID,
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

func (b *Birth) CreateCommand(
	ctx context.Context,
	spaceID string,
	cwd string,
	argv []string,
	environ []string,
	onExit func(code int, screen string),
) (
	sessionID string,
	err error,
) {
	if err := b.reaps.Admit(); err != nil {
		return "", err
	}
	sessionID = uuid.NewString()
	s, err := session.NewCommand(
		b.renderer, sessionID, argv, cwd, env.WithDefaults(environ),
		commandCols, commandRows, noScrollback, b.birthTheme(ctx),
	)
	if err != nil {
		b.reaps.Abandon()
		return "", commandFailure(argv, err)
	}
	b.adopt(ctx, &entry.Entry{
		ID:      sessionID,
		Owner:   entry.Owner{SpaceID: spaceID},
		Command: true,
		State:   entry.Live,
		Shell:   s.Shell(),
		CWD:     cwd,
		OnExit:  onExit,
	}, s)
	return sessionID, nil
}

func commandFailure(
	argv []string,
	err error,
) error {
	if errors.Is(err, exec.ErrNotFound) {
		return fmt.Errorf("%w: %s", domain.ErrTerminalCommandNotFound, argv[0])
	}
	return fmt.Errorf("terminal: create command: %w", err)
}
