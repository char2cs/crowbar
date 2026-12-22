package agent_test

import (
	"context"
	"database/sql"
	"errors"
	"go/build"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelterminal "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/permission"
	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/eventstore"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const (
	spaceID   = "s1"
	rootDir   = "/space"
	folderKey = "f1"
	folderDir = "/space/wt"
	targetKey = "f2"
	targetDir = "/space/wt2"
	requestID = "req-1"
	offsetSeq = 7
	claude    = "claude"

	rootImport = "github.com/char2cs/crowbar/api/internal/engine/agent"
)

func createdAt() time.Time {
	return time.Unix(100, 0).UTC()
}

type outbox struct {
	onEmit *atomic.Pointer[func(fact event.Fact)]
}

func (o outbox) emitted(
	fact event.Fact,
) {
	if hook := o.onEmit.Load(); hook != nil {
		(*hook)(fact)
	}
}

func (o outbox) Emit(
	ctx context.Context,
	tx any,
	fact event.Fact,
) error {
	conn, ok := tx.(*sql.Tx)
	if !ok {
		return errors.New("outbox: not the writer's transaction")
	}
	_, err := conn.ExecContext(ctx, "INSERT INTO fake_outbox (id, name, target) VALUES (?, ?, ?)", fact.ID, fact.Name, fact.Target)
	o.emitted(fact)
	return err
}

type placed struct {
	thread    thread.ID
	placement folder.Placement
}

type fakePlacement struct {
	mu     sync.Mutex
	placed []placed
	paths  map[string]string
	owners map[string]string
}

func (p *fakePlacement) Place(
	_ context.Context,
	_ string,
	id thread.ID,
	placement folder.Placement,
) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.placed = append(p.placed, placed{thread: id, placement: placement})
	return nil
}

func (p *fakePlacement) Path(
	_ context.Context,
	folderID string,
) (
	string,
	error,
) {
	return p.paths[folderID], nil
}

func (p *fakePlacement) State(
	context.Context,
	string,
) (
	folder.State,
	error,
) {
	return folder.Ready(), nil
}

func (p *fakePlacement) Owner(
	_ context.Context,
	folderID string,
) (
	string,
	error,
) {
	return p.owners[folderID], nil
}

type fakeLedger struct {
	mu     sync.Mutex
	states map[string]modelledger.State
	rows   map[string][]modelledger.Row
	seq    int64

	subscribers []func(string, []modelledger.Row, modelledger.State)
}

func (l *fakeLedger) Do(
	_ context.Context,
	id string,
	decide func(modelledger.State) ([]modelledger.Row, error),
) (
	[]modelledger.Row,
	modelledger.State,
	error,
) {
	l.mu.Lock()
	rows, err := decide(l.states[id].Clone())
	if err != nil || len(rows) == 0 {
		state := l.states[id].Clone()
		l.mu.Unlock()
		return nil, state, err
	}
	state := l.appendLocked(id, rows)
	l.mu.Unlock()
	l.notify(id, rows, state)
	return rows, state, nil
}

func (l *fakeLedger) Append(
	_ context.Context,
	id string,
	rows ...modelledger.Row,
) (
	[]modelledger.Row,
	modelledger.State,
	error,
) {
	l.mu.Lock()
	state := l.appendLocked(id, rows)
	l.mu.Unlock()
	l.notify(id, rows, state)
	return rows, state, nil
}

func (l *fakeLedger) Subscribe(
	fn func(chatID string, rows []modelledger.Row, state modelledger.State),
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.subscribers = append(l.subscribers, fn)
}

func (l *fakeLedger) notify(
	id string,
	rows []modelledger.Row,
	state modelledger.State,
) {
	l.mu.Lock()
	subscribers := append([]func(string, []modelledger.Row, modelledger.State){}, l.subscribers...)
	l.mu.Unlock()
	for _, fn := range subscribers {
		fn(id, rows, state)
	}
}

func (l *fakeLedger) State(
	_ context.Context,
	id string,
) (
	modelledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.states[id].Clone(), nil
}

func (l *fakeLedger) appendLocked(
	id string,
	rows []modelledger.Row,
) modelledger.State {
	state := l.states[id].Clone()
	for i := range rows {
		l.seq++
		rows[i].Seq = l.seq
		state.Apply(rows[i])
		l.rows[id] = append(l.rows[id], rows[i])
	}
	l.states[id] = state
	return state
}

func (l *fakeLedger) Read(
	_ context.Context,
	id string,
	afterSeq int64,
	limit int,
) (
	page []modelledger.Row,
	err error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, row := range l.rows[id] {
		if row.Seq > afterSeq && len(page) < limit {
			page = append(page, row)
		}
	}
	return page, nil
}

func (l *fakeLedger) View(
	_ context.Context,
	id string,
	fn func(modelledger.State) error,
) error {
	l.mu.Lock()
	state := l.states[id].Clone()
	l.mu.Unlock()
	return fn(state)
}

func (l *fakeLedger) Watch(
	_ context.Context,
	id string,
) (
	modelledger.State,
	<-chan struct{},
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.states[id].Clone(), make(chan struct{}), nil
}

type fakeFooters map[extension.ID]bool

func (f fakeFooters) DeclaresFooter(
	_ context.Context,
	extension extension.ID,
) (
	bool,
	error,
) {
	return f[extension], nil
}

type fakeFolders struct{}

func (fakeFolders) Root(
	context.Context,
	string,
) (
	string,
	error,
) {
	return rootDir, nil
}

type fakeSubtrees map[string][]string

func (s fakeSubtrees) Subtree(
	_ context.Context,
	id string,
) (
	[]string,
	error,
) {
	if members, ok := s[id]; ok {
		return members, nil
	}
	return []string{id}, nil
}

func (fakeSubtrees) Ancestors(
	context.Context,
	string,
) (
	[]string,
	error,
) {
	return nil, nil
}

type fakeDefaults struct {
	rows map[string]permission.PermissionDefault
	err  error
}

func (d *fakeDefaults) FindByKey(
	_ context.Context,
	id string,
) (
	*permission.PermissionDefault,
	error,
) {
	if d.err != nil {
		return nil, d.err
	}
	row, ok := d.rows[id]
	if !ok {
		return nil, nil
	}
	return &row, nil
}

func (d *fakeDefaults) Save(
	_ context.Context,
	item permission.PermissionDefault,
) error {
	d.rows[item.ID] = item
	return nil
}

func (d *fakeDefaults) Delete(
	_ context.Context,
	id string,
) error {
	delete(d.rows, id)
	return nil
}

type world struct {
	db          *sql.DB
	agent       *agent.Agent
	placement   *fakePlacement
	ledger      *fakeLedger
	subtrees    fakeSubtrees
	defaults    *fakeDefaults
	home        string
	blobs       *fakeBlobs
	preferences *fakePreferences
	terminal    *fakeTerminal
	letters     *fakeDeadLetters
	telemetry   *memoryTelemetry
	operations  *fakeOperations
	parked      *fakeParkedOperations
	threadsAt   *fakeThreadFolders
	owned       *fakeOwnedFolders
	onEmit      *atomic.Pointer[func(fact event.Fact)]
}

func newWorld(
	t *testing.T,
) world {
	t.Helper()
	return newWorldWith(t, fakeBin{})
}

func newWorldWith(
	t *testing.T,
	bin port.BinPath,
) (
	w world,
) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "agent.db")
	gormDB, err := sqlite.OpenDB(path)
	require.NoError(t, err)
	db, err := gormDB.DB()
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), "CREATE TABLE IF NOT EXISTS fake_outbox (id TEXT, name TEXT, target TEXT)")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	events, err := eventstore.NewEventStore(path)
	require.NoError(t, err)
	snapshots, err := eventstore.NewSnapshotStore(path)
	require.NoError(t, err)
	home := t.TempDir()
	w = world{
		db:          db,
		home:        home,
		blobs:       &fakeBlobs{},
		preferences: &fakePreferences{},
		placement:   &fakePlacement{paths: map[string]string{folderKey: folderDir, targetKey: targetDir}},
		ledger:      &fakeLedger{states: map[string]modelledger.State{}, rows: map[string][]modelledger.Row{}},
		terminal:    &fakeTerminal{},
		letters:     &fakeDeadLetters{},
		telemetry:   &memoryTelemetry{},
		operations:  &fakeOperations{},
		parked:      &fakeParkedOperations{},
		threadsAt:   &fakeThreadFolders{},
		owned:       &fakeOwnedFolders{},
		subtrees:    fakeSubtrees{},
		defaults:    &fakeDefaults{rows: map[string]permission.PermissionDefault{}},
		onEmit:      &atomic.Pointer[func(fact event.Fact)]{},
	}
	w.agent, err = agent.New(t.Context(), agent.Ports{
		Home:                home,
		DB:                  db,
		Events:              events,
		Snapshots:           snapshots,
		Emitter:             outbox{onEmit: w.onEmit},
		Placement:           w.placement,
		PlacementOwner:      w.placement,
		Ledger:              w.ledger,
		LedgerReader:        w.ledger,
		LedgerSweep:         fakeLedgerSweep{ledger: w.ledger},
		LedgerOwners:        fakeLedgerOwners{},
		LedgerWindow:        fakeLedgerWindow{},
		LedgerDeadLetters:   w.letters,
		LedgerFeed:          w.ledger,
		ThreadFolders:       w.threadsAt,
		OwnedFolders:        w.owned,
		ThreadOffset:        fakeOffset(offsetSeq),
		Operations:          w.operations,
		ParkedOperations:    w.parked,
		Terminal:            w.terminal,
		PlacementFolders:    fakeFolders{},
		FooterDeclarer:      fakeFooters{},
		PlacementTree:       w.subtrees,
		TerminalScreen:      fakeScreen{state: modelterminal.ScreenState{Text: "❯\u00a0", CursorCol: 2, BracketedPaste: true}},
		Paths:               fakePaths{},
		BinPath:             bin,
		HookURL:             fakeHookURL{},
		Servers:             fakeServers{},
		Blobs:               w.blobs,
		BlobNaming:          fakeBlobNaming{},
		PromptTexts:         fakeTexts{},
		HandoffTexts:        fakeTexts{},
		ChatTelemetry:       w.telemetry,
		DaemonHost:          "127.0.0.1:7777",
		CrowbarBin:          "crowbar",
		AnswerAfter:         time.After,
		HTTP:                http.DefaultClient,
		ProviderPreferences: w.preferences,
		ManifestFetch:       &memoryManifest{},
		PermissionDefaults:  w.defaults,
		Now:                 createdAt,
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = w.agent.Shutdown(context.WithoutCancel(t.Context())) })
	return w
}

func (w world) create(
	t *testing.T,
	id string,
) agent.Thread {
	t.Helper()
	record, err := w.agent.Threads().Create(t.Context(), agent.ThreadSpec{
		ID: id, SpaceID: spaceID, Folder: folderKey, Prompt: "hello", ProviderID: claude, Surface: agent.SurfaceChat,
	})
	require.NoError(t, err)
	return record
}

func TestNew_BuildsTheThreadsRoleOverItsPorts(t *testing.T) {
	w := newWorld(t)

	record := w.create(t, "t1")

	assert.Equal(t, folderDir, record.Cwd)
	assert.Equal(t, permission.PermissionLevels()[2], record.PermissionLevel)
}

func TestShutdown_ClosesTheThreadRecords(t *testing.T) {
	w := newWorld(t)

	require.NoError(t, w.agent.Shutdown(t.Context()))
}

func TestStages_NeverImportTheRoot(t *testing.T) {
	var dirs []string
	for _, tree := range []string{"internal", "port", "descriptor"} {
		dirs = slices.Concat(dirs, packageDirs(t, tree))
	}
	var offenders []string
	for _, dir := range dirs {
		if slices.Contains(importsOf(t, dir), rootImport) {
			offenders = append(offenders, dir)
		}
	}

	assert.Empty(t, offenders)
}

func packageDirs(
	t *testing.T,
	tree string,
) (
	dirs []string,
) {
	t.Helper()
	collect := func(
		path string,
		entry fs.DirEntry,
		err error,
	) error {
		if err == nil && entry.IsDir() {
			dirs = append(dirs, path)
		}
		return err
	}
	require.NoError(t, filepath.WalkDir(tree, collect))
	return dirs
}

func importsOf(
	t *testing.T,
	dir string,
) (
	imports []string,
) {
	t.Helper()
	pkg, err := build.ImportDir(dir, 0)
	var empty *build.NoGoError
	if errors.As(err, &empty) {
		return nil
	}
	require.NoError(t, err)
	return slices.Concat(pkg.Imports, pkg.TestImports, pkg.XTestImports)
}

func (w world) announced(
	t *testing.T,
	target string,
) (
	names []event.Name,
) {
	t.Helper()
	rows, err := w.db.QueryContext(t.Context(), "SELECT name FROM fake_outbox WHERE target = ? ORDER BY rowid", target)
	require.NoError(t, err)
	defer func() { require.NoError(t, rows.Close()) }()
	for rows.Next() {
		var name event.Name
		require.NoError(t, rows.Scan(&name))
		names = append(names, name)
	}
	require.NoError(t, rows.Err())
	return names
}

type gatedBin struct {
	entered  chan struct{}
	release  chan struct{}
	finished *atomic.Bool
	once     *sync.Once
}

func (g gatedBin) Resolve(
	string,
) string {
	g.once.Do(func() { close(g.entered) })
	<-g.release
	g.finished.Store(true)
	return os.Args[0]
}

func TestAgentWarmCatalog_ReturnsAtOnceAndShutdownWaitsForIt(t *testing.T) {
	gate := gatedBin{entered: make(chan struct{}), release: make(chan struct{}), finished: &atomic.Bool{}, once: &sync.Once{}}
	w := newWorldWith(t, gate)

	w.agent.WarmCatalog(t.Context())
	<-gate.entered
	assert.False(t, gate.finished.Load())
	done := make(chan error, 1)
	go func() { done <- w.agent.Shutdown(context.WithoutCancel(t.Context())) }()
	close(gate.release)

	require.NoError(t, <-done)
	assert.True(t, gate.finished.Load())
}
