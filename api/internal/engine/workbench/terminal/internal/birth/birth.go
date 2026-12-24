package birth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"slices"

	"github.com/google/uuid"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/catalog"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/palette"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/renderer"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session/entry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session/persist"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/spec"
	sessionrow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/store/session"
)

const (
	commandCols  = 80
	commandRows  = 24
	noScrollback = 0
)

type Birth struct {
	reg         *lifecycle.Registry
	life        *lifecycle.Lifecycle
	store       *persist.Archive
	reaps       *lifecycle.Tracker
	renderer    renderer.Renderer
	themes      Themes
	profiles    Profiles
	maxSessions int
}

func New(
	reg *lifecycle.Registry,
	life *lifecycle.Lifecycle,
	store *persist.Archive,
	reaps *lifecycle.Tracker,
	view renderer.Renderer,
	themes Themes,
	profiles Profiles,
	maxSessions int,
) *Birth {
	return &Birth{
		reg:         reg,
		life:        life,
		store:       store,
		reaps:       reaps,
		renderer:    view,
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
	owner domainterminal.Owner,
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
	resolved := catalog.Resolve(chosen, cwd)
	if err := b.reaps.Admit(); err != nil {
		return "", fmt.Errorf("terminal: create: %w", err)
	}
	sessionID = uuid.NewString()
	s, err := session.New(
		b.renderer, sessionID, resolved.Shell, resolved.CWD, profileID, spec.Pty(), 0, 0, noScrollback, b.birthTheme(ctx),
	)
	if err != nil {
		b.reaps.Abandon()
		return "", fmt.Errorf("terminal: create: %w", err)
	}
	created := &entry.Entry{
		ID:        sessionID,
		Owner:     owner,
		State:     entry.Live,
		Shell:     resolved.Shell,
		CWD:       resolved.CWD,
		ProfileID: profileID,
	}
	b.adopt(ctx, created, s)
	b.save(ctx, created)
	runStartup(s, resolved.Startup)
	return sessionID, nil
}

func (b *Birth) save(
	ctx context.Context,
	ent *entry.Entry,
) {
	ent.Mu.Lock()
	defer ent.Mu.Unlock()
	b.store.SaveCreated(ctx, ent)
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
		b.renderer, sessionID, argv, cwd, spec.WithDefaults(environ),
		commandCols, commandRows, noScrollback, b.birthTheme(ctx),
	)
	if err != nil {
		b.reaps.Abandon()
		return "", commandFailure(argv, err)
	}
	b.adopt(ctx, &entry.Entry{
		ID:      sessionID,
		Owner:   domainterminal.Owner{SpaceID: spaceID},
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
		return fmt.Errorf("%w: %s", domainterminal.ErrCommandNotFound, argv[0])
	}
	return fmt.Errorf("terminal: create command: %w", err)
}

func (b *Birth) RestorePersisted(
	ctx context.Context,
	absent func(context.Context, domainterminal.Owner) bool,
) error {
	rows, err := b.store.List(ctx)
	if err != nil {
		return fmt.Errorf("terminal: restore: list: %w", err)
	}
	slices.SortStableFunc(rows, newestFirst)
	counts := make(map[outcome]int)
	for _, row := range rows {
		counts[b.restoreRow(ctx, row, absent)]++
	}
	if len(rows) > 0 {
		slog.InfoContext(ctx, "terminal: restored persisted sessions",
			"restored", counts[outcomeRestored],
			"dropped_orphans", counts[outcomeDropped],
			"evicted_over_cap", counts[outcomeEvicted],
		)
	}
	return nil
}

func (b *Birth) restoreRow(
	ctx context.Context,
	row sessionrow.Row,
	absent func(context.Context, domainterminal.Owner) bool,
) outcome {
	owner := domainterminal.Owner{SpaceID: row.SpaceID, ThreadID: row.ThreadID, FolderID: row.FolderID}
	gone := owner.Key() == "" || absent(ctx, owner)
	if gone {
		b.store.DeleteRow(ctx, row.ID)
		b.store.DeleteScrollback(owner, row.ID)
		return outcomeDropped
	}
	if len(b.reg.IDs()) >= b.maxSessions {
		b.store.DeleteRow(ctx, row.ID)
		b.store.DeleteScrollback(owner, row.ID)
		return outcomeEvicted
	}
	b.reg.Register(&entry.Entry{
		ID:         row.ID,
		Owner:      owner,
		State:      entry.Suspended,
		Shell:      row.Shell,
		CWD:        row.CWD,
		ProfileID:  row.ProfileID,
		Blob:       b.store.ReadScrollback(owner, row.ID),
		LastActive: row.LastActiveAt,
	})
	return outcomeRestored
}

func newestFirst(
	a sessionrow.Row,
	b sessionrow.Row,
) int {
	return b.LastActiveAt.Compare(a.LastActiveAt)
}

const restoreHomeNotice = "\r\n[crowbar] previous directory unavailable; restored in %s\r\n"

func (b *Birth) Restore(
	ctx context.Context,
	ent *entry.Entry,
) (
	effects []func(),
	err error,
) {
	if err := b.reaps.Admit(); err != nil {
		return nil, fmt.Errorf("terminal: restore: %w", err)
	}
	cwd, notice := resolveRestoreCWD(ent.CWD)
	s, err := b.respawnShell(ctx, ent, cwd, notice)
	if err != nil {
		b.reaps.Abandon()
		return b.life.End(ctx, ent, entry.Removed, lifecycle.NoExitCode), fmt.Errorf("terminal: restore: spawn: %w", err)
	}
	ent.State = entry.Live
	ent.Sess.Store(s)
	ent.CWD = cwd
	ent.Blob = nil
	b.life.Watch(ctx, ent, s)
	b.reaps.Settle()
	b.store.SaveMeta(ctx, ent, persist.RowDetached)
	return nil, nil
}

func resolveRestoreCWD(
	cwd string,
) (
	resolved string,
	notice []byte,
) {
	if dirExists(cwd) {
		return cwd, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}
	return home, fmt.Appendf(nil, restoreHomeNotice, home)
}

func dirExists(
	path string,
) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func (b *Birth) birthTheme(
	ctx context.Context,
) spec.Option {
	stored, ok, err := b.themes.Get(ctx)
	if err != nil {
		slog.Warn("terminal: host theme unavailable at birth", "err", err)
	}
	if !ok {
		return spec.WithTheme(nil, nil)
	}
	return spec.WithTheme(palette.ParseHex(stored.Background), palette.ParseHex(stored.Foreground))
}

func (b *Birth) respawnShell(
	ctx context.Context,
	ent *entry.Entry,
	cwd string,
	notice []byte,
) (
	s *session.Session,
	err error,
) {
	s, err = session.NewRestored(
		b.renderer, ent.ID, ent.Shell, cwd, ent.ProfileID, spec.Pty(), ent.Blob, b.birthTheme(ctx),
	)
	if err != nil {
		return nil, err
	}
	if len(notice) > 0 {
		s.InjectLocal(notice)
	}
	return s, nil
}

func (b *Birth) profileFor(
	ctx context.Context,
	profileID string,
) (
	catalog.Profile,
	error,
) {
	if profileID == "" {
		return catalog.Profile{}, nil
	}
	row, ok, err := b.profiles.Get(ctx, profileID)
	if err != nil {
		return catalog.Profile{}, err
	}
	if !ok {
		return catalog.Profile{}, fmt.Errorf("%w: %s", catalog.ErrNotFound, profileID)
	}
	return catalog.Profile{
		Shell:            row.Shell,
		StartupDirectory: row.StartupDirectory,
		StartupCommands:  row.StartupCommands,
	}, nil
}
