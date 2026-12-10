package session

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/unix"
)

var ErrEmptyCommand = errors.New("session: command requires a non-empty argv")

type Session struct {
	id                     string
	ptmx                   *os.File
	cmd                    *exec.Cmd
	model                  Screen
	serializer             Serializer
	renderer               Renderer
	mu                     sync.Mutex
	clients                map[*client]struct{}
	done                   chan struct{}
	once                   sync.Once
	loops                  sync.WaitGroup
	dirty                  bool
	screenGen              uint64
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
	emitter                Emitter
	lastEmitAt             time.Time
	emitTimer              *time.Timer

	themeEmitted     bool
	themeEmittedMode ThemeMode
}

func newBareSession(
	renderer Renderer,
	id string,
	shell string,
	cwd string,
	profileID string,
) (s *Session) {
	s = &Session{
		id:             id,
		renderer:       renderer,
		clients:        make(map[*client]struct{}),
		done:           make(chan struct{}),
		cwd:            cwd,
		shell:          shell,
		profileID:      profileID,
		exitCode:       -1,
		emitter:        renderer.NewEmitter(),
		foregroundPgid: ptyForegroundPgid,
		pgidOf:         unix.Getpgid,
		now:            time.Now,
		pumpNotify:     make(chan struct{}, 1),
	}
	s.sampleForegroundLocked = s.checkForegroundResetLocked
	return s
}

func newSpawnParams(
	cols int,
	rows int,
	scrollbackLines int,
	opts []Option,
) (p spawnParams) {
	p = spawnParams{Cols: cols, Rows: rows, ScrollbackLines: scrollbackLines}
	for _, o := range opts {
		o(&p)
	}
	return p
}

func New(
	renderer Renderer,
	id string,
	shell string,
	cwd string,
	profileID string,
	env []string,
	cols int,
	rows int,
	scrollbackLines int,
	opts ...Option,
) (
	*Session,
	error,
) {
	s := newBareSession(renderer, id, shell, cwd, profileID)
	return s.launch(shell, nil, env, newSpawnParams(cols, rows, scrollbackLines, opts))
}

func NewRestored(
	renderer Renderer,
	id string,
	shell string,
	cwd string,
	profileID string,
	env []string,
	rawBlob []byte,
	opts ...Option,
) (
	*Session,
	error,
) {
	s := newBareSession(renderer, id, shell, cwd, profileID)
	p := newSpawnParams(0, 0, 0, opts)
	p.Blob = rawBlob
	return s.launch(shell, nil, env, p)
}

func NewCommand(
	renderer Renderer,
	id string,
	argv []string,
	cwd string,
	env []string,
	cols int,
	rows int,
	scrollbackLines int,
	opts ...Option,
) (
	*Session,
	error,
) {
	if len(argv) == 0 {
		return nil, ErrEmptyCommand
	}
	s := newBareSession(renderer, id, strings.Join(argv, " "), cwd, "")
	s.command = true
	return s.launch(argv[0], argv[1:], env, newSpawnParams(cols, rows, scrollbackLines, opts))
}

func (s *Session) launch(
	name string,
	args []string,
	env []string,
	p spawnParams,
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
	return len(s.clients)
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

func (s *Session) IsCommand() bool {
	return s.command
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
