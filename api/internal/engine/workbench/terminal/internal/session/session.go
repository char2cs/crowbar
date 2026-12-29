package session

import (
	"errors"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/unix"

	"github.com/char2cs/crowbar/api/internal/core/safego"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/frame"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/palette"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/renderer"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/renderer/diff"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/renderer/serialize"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/capability"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session/tty"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/spec"
)

const (
	responseReplyBufDepth = 64
	replyWriterName       = "terminal.session.replyWriter"
)

var ErrEmptyCommand = errors.New("session: command requires a non-empty argv")

type Session struct {
	id                     string
	ptmx                   *os.File
	cmd                    *exec.Cmd
	model                  screen.Screen
	serializer             serialize.Encoder
	renderer               renderer.Renderer
	mu                     sync.Mutex
	hub                    *frame.Hub
	done                   chan struct{}
	once                   sync.Once
	loops                  sync.WaitGroup
	dirty                  bool
	screenGen              uint64
	screenMoved            chan struct{}
	unfinished             bool
	outputReady            func(ptmx *os.File) bool
	exitCode               int
	cwd                    string
	shell                  string
	profileID              string
	command                bool
	lastBlob               []byte
	modelPanics            int
	cols, rows, scrollback int
	replySink              func([]byte)
	lastForegroundPgid     int
	lastFgSampleAt         time.Time
	sampleForegroundLocked func()
	foregroundPgid         func(ptmx *os.File) (int, error)
	pgidOf                 func(pid int) (int, error)
	now                    func() time.Time
	pumpNotify             chan struct{}
	emitter                diff.Emitter
	lastEmitAt             time.Time
	emitTimer              *time.Timer

	themeEmitted     bool
	themeEmittedMode palette.Mode
}

func newBareSession(
	view renderer.Renderer,
	id string,
	shell string,
	cwd string,
	profileID string,
) (s *Session) {
	s = &Session{
		id:             id,
		renderer:       view,
		hub:            frame.NewHub(),
		done:           make(chan struct{}),
		cwd:            cwd,
		shell:          shell,
		profileID:      profileID,
		exitCode:       -1,
		emitter:        view.NewEmitter(),
		foregroundPgid: tty.ForegroundPgid,
		pgidOf:         unix.Getpgid,
		outputReady:    tty.Ready,
		now:            time.Now,
		pumpNotify:     make(chan struct{}, 1),
	}
	s.sampleForegroundLocked = s.checkForegroundResetLocked
	return s
}

func New(
	view renderer.Renderer,
	id string,
	shell string,
	cwd string,
	profileID string,
	env []string,
	cols int,
	rows int,
	scrollbackLines int,
	opts ...spec.Option,
) (
	*Session,
	error,
) {
	s := newBareSession(view, id, shell, cwd, profileID)
	return s.launch(shell, nil, env, spec.NewParams(cols, rows, scrollbackLines, opts))
}

func NewRestored(
	view renderer.Renderer,
	id string,
	shell string,
	cwd string,
	profileID string,
	env []string,
	rawBlob []byte,
	opts ...spec.Option,
) (
	*Session,
	error,
) {
	s := newBareSession(view, id, shell, cwd, profileID)
	p := spec.NewParams(0, 0, 0, opts)
	p.Blob = rawBlob
	return s.launch(shell, nil, env, p)
}

func NewCommand(
	view renderer.Renderer,
	id string,
	argv []string,
	cwd string,
	env []string,
	cols int,
	rows int,
	scrollbackLines int,
	opts ...spec.Option,
) (
	*Session,
	error,
) {
	if len(argv) == 0 {
		return nil, ErrEmptyCommand
	}
	s := newBareSession(view, id, strings.Join(argv, " "), cwd, "")
	s.command = true
	return s.launch(argv[0], argv[1:], env, spec.NewParams(cols, rows, scrollbackLines, opts))
}

func (s *Session) launch(
	name string,
	args []string,
	env []string,
	p spec.Params,
) (
	*Session,
	error,
) {
	if err := s.spawn(name, args, env, p); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Session) ID() string {
	return s.id
}

func (s *Session) Done() <-chan struct{} {
	return s.done
}

func (s *Session) AttachedCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hub.Len()
}

func (s *Session) CWD() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cwd
}

func (s *Session) Shell() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.shell
}

func (s *Session) ProfileID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.profileID
}

func (s *Session) IsIdle() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.isIdleLocked()
}

func (s *Session) ExitCode() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.exitCode
}

func applyBirthTheme(
	scr screen.Screen,
	p spec.Params,
) {
	noTheme := p.ThemeBg == nil && p.ThemeFg == nil
	if !scr.Live() || noTheme {
		return
	}
	if themed, ok := scr.Input.(capability.ThemeAware); ok {
		themed.SetDefaultColors(p.ThemeBg, p.ThemeFg)
	}
}

func (s *Session) spawn(
	name string,
	args []string,
	env []string,
	p spec.Params,
) error {
	size, redraw := spec.Resolve(p)
	s.cols, s.rows, s.scrollback = size.Cols, size.Rows, size.ScrollbackLines

	cmd, err := tty.Command(name, args, s.cwd, env)
	if err != nil {
		return err
	}
	ptmx, err := tty.Start(cmd, s.cols, s.rows)
	if err != nil {
		return err
	}

	s.model, s.serializer = s.renderer.NewScreen(s.cols, s.rows, s.scrollback)
	if len(redraw) > 0 {
		s.model.Write(redraw)
	}
	applyBirthTheme(s.model, p)

	s.ptmx = ptmx
	s.cmd = cmd
	if len(redraw) == 0 {
		s.latchForeground()
	}
	s.startResponseSink(s.ptmx)

	s.loops.Add(1)
	go s.pump()
	return nil
}

func (s *Session) startResponseSink(
	ptmx *os.File,
) {
	replyCh := make(chan []byte, responseReplyBufDepth)
	s.loops.Add(1)
	safego.Go(replyWriterName, func() {
		defer s.loops.Done()
		s.writeReplies(ptmx, replyCh)
	})
	s.replySink = func(reply []byte) {
		select {
		case replyCh <- reply:
		default:
		}
	}
	s.model.SetResponseSink(s.replySink)
}

func (s *Session) writeReplies(
	ptmx *os.File,
	replies <-chan []byte,
) {
	for {
		select {
		case reply := <-replies:
			s.deliverReply(ptmx, reply)
		case <-s.done:
			return
		}
	}
}

func (s *Session) deliverReply(
	ptmx *os.File,
	reply []byte,
) {
	if _, err := ptmx.Write(reply); err != nil {
		slog.Warn("terminal: device-query reply not delivered", "session", s.id, "err", err)
	}
}
