package agent_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"go/build"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	extensionservice "github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/extension"
	extthread "github.com/char2cs/crowbar/api/internal/engine/extension/port/thread"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/eventstore"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/core/paths"
	domainagent "github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/revive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/step"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
	modelterminal "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/run"
	threadservice "github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/deadletter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
	"github.com/char2cs/crowbar/api/internal/testutil/peer"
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
	extensionID extension.ID,
) (
	bool,
	error,
) {
	return f[extensionID], nil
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
	rows map[string]setting.PermissionDefault
	err  error
}

func (d *fakeDefaults) FindByKey(
	_ context.Context,
	id string,
) (
	*setting.PermissionDefault,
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
	item setting.PermissionDefault,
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
	bin env.BinPath,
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
		defaults:    &fakeDefaults{rows: map[string]setting.PermissionDefault{}},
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
	t.Cleanup(func() { _ = w.agent.Lifecycle.Shutdown(context.WithoutCancel(t.Context())) })
	return w
}

func (w world) create(
	t *testing.T,
	id string,
) agent.Thread {
	t.Helper()
	record, err := w.agent.ThreadEditor.Create(t.Context(), agent.ThreadSpec{
		ID: id, SpaceID: spaceID, Folder: folderKey, Prompt: "hello", ProviderID: claude, Surface: agent.SurfaceChat,
	})
	require.NoError(t, err)
	return record
}

func TestNew_BuildsTheThreadsRoleOverItsPorts(t *testing.T) {
	w := newWorld(t)

	record := w.create(t, "t1")

	assert.Equal(t, folderDir, record.Cwd)
	assert.Equal(t, setting.PermissionLevels()[2], record.PermissionLevel)
}

func TestShutdown_ClosesTheThreadRecords(t *testing.T) {
	w := newWorld(t)

	require.NoError(t, w.agent.Lifecycle.Shutdown(t.Context()))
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

	w.agent.Lifecycle.WarmCatalog(t.Context())
	<-gate.entered
	assert.False(t, gate.finished.Load())
	done := make(chan error, 1)
	go func() { done <- w.agent.Lifecycle.Shutdown(context.WithoutCancel(t.Context())) }()
	close(gate.release)

	require.NoError(t, <-done)
	assert.True(t, gate.finished.Load())
}

var errNotOwned = errors.New("fake: the extension owns no such folder")

type fakeScreen struct {
	state modelterminal.ScreenState
}

func (f fakeScreen) ScreenState(
	string,
) (
	modelterminal.ScreenState,
	error,
) {
	return f.state, nil
}

func (fakeScreen) Screen(
	string,
	uint64,
) (
	string,
	uint64,
	bool,
) {
	return "", 0, false
}

type fakePaths struct{}

func (p fakePaths) AttachmentsDir(
	crowbarHome string,
	threadID string,
) string {
	return filepath.Join(crowbarHome, "attachments", threadID)
}

func (p fakePaths) RelayDir(
	crowbarHome string,
	threadID string,
) string {
	return filepath.Join(crowbarHome, "relay", threadID)
}

func (p fakePaths) RunnerDir(
	crowbarHome string,
	threadID string,
	runnerID string,
	provider string,
) string {
	return filepath.Join(crowbarHome, "runners", threadID, runnerID, provider)
}

type fakeBin struct{}

func (fakeBin) Resolve(
	string,
) string {
	return os.Args[0]
}

type fakeHookURL struct{}

func (fakeHookURL) Read(
	home string,
) (
	string,
	error,
) {
	return "http://127.0.0.1:7777/" + filepath.Base(home), nil
}

type fakeServers struct{}

func (fakeServers) Names(
	context.Context,
	string,
	string,
) (
	[]string,
	error,
) {
	return []string{"extra"}, nil
}

type fakeBlobs struct {
	mu    sync.Mutex
	items [][]byte
}

func (b *fakeBlobs) Put(
	data []byte,
) (
	string,
	error,
) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.items = append(b.items, data)
	return fmt.Sprintf("blob-%d", len(b.items)-1), nil
}

func (b *fakeBlobs) Get(
	ref string,
) (
	[]byte,
	error,
) {
	b.mu.Lock()
	defer b.mu.Unlock()
	var index int
	if _, err := fmt.Sscanf(ref, "blob-%d", &index); err != nil || index >= len(b.items) {
		return nil, fmt.Errorf("blob %q not found", ref)
	}
	return b.items[index], nil
}

type fakePreferences struct {
	mu   sync.Mutex
	rows map[string]domainagent.ProviderPreference
}

func (p *fakePreferences) FindByKey(
	_ context.Context,
	id string,
) (
	*domainagent.ProviderPreference,
	error,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	row, ok := p.rows[id]
	if !ok {
		return nil, nil
	}
	return &row, nil
}

func (p *fakePreferences) Save(
	_ context.Context,
	item domainagent.ProviderPreference,
) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.rows == nil {
		p.rows = map[string]domainagent.ProviderPreference{}
	}
	p.rows[item.ProviderID] = item
	return nil
}

func (p *fakePreferences) Delete(
	_ context.Context,
	id string,
) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.rows, id)
	return nil
}

func (p *fakePreferences) FindAll(
	context.Context,
) (
	rows []domainagent.ProviderPreference,
	err error,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, row := range p.rows {
		rows = append(rows, row)
	}
	return rows, nil
}

type memoryManifest struct {
	mu  sync.Mutex
	row *domainagent.ModelManifestFetch
}

func (m *memoryManifest) FindByKey(
	context.Context,
	string,
) (
	*domainagent.ModelManifestFetch,
	error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.row, nil
}

func (m *memoryManifest) Save(
	_ context.Context,
	item domainagent.ModelManifestFetch,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.row = &item
	return nil
}

func (m *memoryManifest) Delete(
	context.Context,
	string,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.row = nil
	return nil
}

type fakeTerminal struct {
	mu       sync.Mutex
	created  [][]string
	written  map[string][]byte
	exits    map[string]func(code int, screen string)
	sessions int
}

func (t *fakeTerminal) CreateCommand(
	_ context.Context,
	_ string,
	_ string,
	argv []string,
	_ []string,
	onExit func(code int, screen string),
) (
	string,
	error,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.sessions++
	id := fmt.Sprintf("session-%d", t.sessions)
	t.created = append(t.created, argv)
	if t.exits == nil {
		t.exits = map[string]func(code int, screen string){}
	}
	t.exits[id] = onExit
	return id, nil
}

func (t *fakeTerminal) TerminateGraceful(
	_ context.Context,
	sessionID string,
) error {
	t.mu.Lock()
	exit := t.exits[sessionID]
	t.mu.Unlock()
	if exit != nil {
		exit(0, "")
	}
	return nil
}

func (t *fakeTerminal) Write(
	_ context.Context,
	sessionID string,
	data []byte,
) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.written == nil {
		t.written = map[string][]byte{}
	}
	t.written[sessionID] = append(t.written[sessionID], data...)
	return nil
}

func (t *fakeTerminal) wrote(
	sessionID string,
) string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return string(t.written[sessionID])
}

type fakeLedgerOwners struct{}

func (fakeLedgerOwners) SessionOwner(
	context.Context,
	string,
	string,
) (
	string,
	bool,
	error,
) {
	return "", false, nil
}

func (fakeLedgerOwners) RelayOwner(
	context.Context,
	string,
) (
	string,
	bool,
	error,
) {
	return "", false, nil
}

func (fakeLedgerOwners) RunnerStart(
	context.Context,
	string,
) (
	string,
	runner.Started,
	bool,
	error,
) {
	return "", runner.Started{}, false, nil
}

type fakeLedgerSweep struct{ ledger *fakeLedger }

func (s fakeLedgerSweep) OpenChats(
	context.Context,
) (
	ids []string,
	err error,
) {
	s.ledger.mu.Lock()
	defer s.ledger.mu.Unlock()
	ids = make([]string, 0, len(s.ledger.rows))
	for id := range s.ledger.rows {
		ids = append(ids, id)
	}
	return ids, nil
}

func (fakeLedgerSweep) CompactingChats(
	context.Context,
) (
	[]string,
	error,
) {
	return nil, nil
}

func (fakeLedgerSweep) Forget(
	context.Context,
	string,
) error {
	return nil
}

type fakeLedgerWindow struct{}

func (fakeLedgerWindow) Window(
	context.Context,
	string,
	modelledger.WindowSpec,
	[]string,
) (
	int64,
	error,
) {
	return 0, nil
}

type fakeDeadLetters struct {
	mu      sync.Mutex
	letters []deadletter.Letter
}

func (d *fakeDeadLetters) DeadLetter(
	_ context.Context,
	letter deadletter.Letter,
) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.letters = append(d.letters, letter)
	return nil
}

func (d *fakeDeadLetters) DeadLetterCount(
	context.Context,
	...string,
) (
	int,
	error,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.letters), nil
}

type fakeOperations struct {
	mu   sync.Mutex
	open []string
}

func (o *fakeOperations) OpenCreates(
	context.Context,
) (
	[]string,
	error,
) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return slices.Clone(o.open), nil
}

func (o *fakeOperations) setOpen(
	ids ...string,
) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.open = ids
}

type fakeBlobNaming struct{}

func (fakeBlobNaming) Naming() func() {
	return func() {}
}

type fakeTexts struct{}

func (fakeTexts) HandoffPointer() string {
	return "handoff pointer"
}

func (fakeTexts) CapabilitiesInstruction() string {
	return "capabilities"
}

func (fakeTexts) Wrapper() string {
	return "history"
}

func (fakeTexts) ResumeWrapper() string {
	return "since you left"
}

func (fakeTexts) Lineage() string {
	return "lineage {lineage}"
}

type memoryTelemetry struct {
	mu   sync.Mutex
	rows map[string]telemetry.ChatTelemetry
}

func (m *memoryTelemetry) FindByKey(
	_ context.Context,
	id string,
) (
	*telemetry.ChatTelemetry,
	error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	row, ok := m.rows[id]
	if !ok {
		return nil, nil
	}
	return &row, nil
}

func (m *memoryTelemetry) Save(
	_ context.Context,
	item telemetry.ChatTelemetry,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.rows == nil {
		m.rows = map[string]telemetry.ChatTelemetry{}
	}
	m.rows[item.ChatID] = item
	return nil
}

func (m *memoryTelemetry) Delete(
	_ context.Context,
	id string,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.rows, id)
	return nil
}

func (m *memoryTelemetry) FindAll(
	context.Context,
) (
	rows []telemetry.ChatTelemetry,
	err error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, row := range m.rows {
		rows = append(rows, row)
	}
	return rows, nil
}

type fakeThreadFolders struct {
	at map[thread.ID]string
	in map[folder.Key][]thread.ID
}

func (f *fakeThreadFolders) FolderOf(
	_ context.Context,
	id thread.ID,
) (
	string,
	error,
) {
	return f.at[id], nil
}

func (f *fakeThreadFolders) ThreadsIn(
	_ context.Context,
	_ extension.ID,
	_ string,
	key folder.Key,
) (
	[]thread.ID,
	error,
) {
	return f.in[key], nil
}

type fakeOwnedFolders struct {
	ids  map[folder.Key]string
	keys map[string]folder.Key
}

func (f *fakeOwnedFolders) FolderID(
	_ context.Context,
	_ extension.ID,
	_ string,
	key folder.Key,
) (
	string,
	error,
) {
	id, ok := f.ids[key]
	if !ok {
		return "", errNotOwned
	}
	return id, nil
}

func (f *fakeOwnedFolders) TargetID(
	ctx context.Context,
	owner extension.ID,
	space string,
	key folder.Key,
) (
	string,
	error,
) {
	if id, err := f.FolderID(ctx, owner, space, key); err == nil {
		return id, nil
	}
	return owned.ReservedID(folder.ExtensionOwner(owner), space, key), nil
}

func (f *fakeOwnedFolders) KeyOf(
	_ context.Context,
	id string,
) (
	folder.Key,
	error,
) {
	return f.keys[id], nil
}

type fakeOffset int64

func (f fakeOffset) Offset(
	context.Context,
) (
	int64,
	error,
) {
	return int64(f), nil
}

func TestFollowingRecords_SendLaunchesUnderTheFollowedLevel(t *testing.T) {
	tests := []struct {
		name     string
		explicit string
		want     string
	}{
		{name: "inherited", want: "full-auto"},
		{name: "explicit", explicit: "trusted", want: "trusted"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := followingWorld(t, tt.explicit)

			_, err := w.agent.Runs.Send(t.Context(), "t1", "hi", uuid.NewString(), "", nil)

			require.NoError(t, err)
			runner, found := agent.StagesOf(w.agent).Live.Table.ByThread("t1")
			require.True(t, found)
			assert.Equal(t, tt.want, runner.LaunchPermissionLevel)
			require.NoError(t, w.agent.Runs.Stop(t.Context(), "t1"))
		})
	}
}

func followingWorld(
	t *testing.T,
	explicit string,
) world {
	t.Helper()
	w := newWorld(t)
	stages := agent.StagesOf(w.agent)
	require.NoError(t, stages.Defaults.Set(t.Context(), "guarded"))
	w.create(t, "t1")
	if explicit != "" {
		require.NoError(t, w.agent.ThreadEditor.SetPermissionLevel(t.Context(), "t1", explicit))
	}
	require.NoError(t, stages.Defaults.Set(t.Context(), "full-auto"))
	return w
}

const (
	codex           = "codex"
	promptRequestID = "6f1c2f6e-3f0a-4c3e-8d0b-1a2b3c4d5e6f"
)

func (w world) liveAPIRunner(
	t *testing.T,
	threadID string,
) *link.Conn[protocol.Conn, *spawn.AliasDescriptor] {
	t.Helper()
	w.seedTurnedSession(t, threadID)
	return w.bindAPIRunner(t, threadID)
}

func (w world) liveUnturnedAPIRunner(
	t *testing.T,
	threadID string,
) *link.Conn[protocol.Conn, *spawn.AliasDescriptor] {
	t.Helper()
	w.seedSession(t, threadID)
	return w.bindAPIRunner(t, threadID)
}

func (w world) seedSession(
	t *testing.T,
	threadID string,
) {
	t.Helper()
	_, err := w.agent.ThreadEditor.Create(t.Context(), agent.ThreadSpec{
		ID: threadID, SpaceID: spaceID, Folder: folderKey, ProviderID: codex, Surface: agent.SurfaceChat,
	})
	require.NoError(t, err)
	bound, err := modelledger.NewRow(modelledger.KindSessionBound, "", "", session.Bound{
		Provider: codex, SessionID: "S1", Cause: runner.CauseAssigned,
	})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, bound)
	require.NoError(t, err)
}

func (w world) seedTurnedSession(
	t *testing.T,
	threadID string,
) {
	t.Helper()
	w.seedSession(t, threadID)
	started, err := modelledger.NewRow(modelledger.KindTurnStarted, "T-1", "", session.TurnStarted{Provider: codex, SessionID: "S1"})
	require.NoError(t, err)
	ended, err := modelledger.NewRow(modelledger.KindTurnEnded, "T-1", "", ledgerturn.Ended{Status: string(prompt.TurnStatusDone)})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, started, ended)
	require.NoError(t, err)
}

func (w world) bindAPIRunner(
	t *testing.T,
	threadID string,
) *link.Conn[protocol.Conn, *spawn.AliasDescriptor] {
	t.Helper()
	stages := agent.StagesOf(w.agent)
	d, err := stages.Descriptors.Get(t.Context(), codex, nil)
	require.NoError(t, err)
	in, out, linePeer := peer.StdioPipe(t)
	go serveHandshake(linePeer)
	driver, err := protocol.StartAPIDriver(t.Context(), d, protocol.JSONRPCStdio{In: in, Out: out}, nil)
	require.NoError(t, err)
	conn := link.NewConn[protocol.Conn, *spawn.AliasDescriptor](driver, func() {}, func() {})
	conn.Agent, conn.Template = d, template.Values{Cwd: folderDir, ChatID: threadID, Tmp: t.TempDir()}
	require.NoError(t, stages.Live.Table.Add(model.Runner{ID: "r1", ProviderID: codex, CurrentChatID: threadID}))
	stages.Live.Table.MarkStarted("r1")
	stages.Live.Conns.Set("r1", conn)
	return conn
}

func serveHandshake(
	linePeer *peer.LinePeer,
) {
	var hello struct {
		ID any `json:"id"`
	}
	if linePeer.ReadJSON(&hello) != nil {
		return
	}
	if linePeer.WriteJSON(map[string]any{"id": hello.ID, "result": map[string]string{}}) != nil {
		return
	}
	_, _ = linePeer.Read()
	_, _ = linePeer.Read()
}

func TestThreadsSetSurface_HandsTheAPIProcessOverToTheNativeView(t *testing.T) {
	w := newWorld(t)
	conn := w.liveAPIRunner(t, "t1")
	live := agent.StagesOf(w.agent).Live

	got, err := w.agent.ThreadEditor.SetSurface(t.Context(), "t1", agent.SurfaceTerminal)

	require.NoError(t, err)
	assert.Equal(t, "session-1", got)
	require.Len(t, w.terminal.created, 1)
	assert.Equal(t, os.Args[0], w.terminal.created[0][0])
	assert.Equal(t, []string{"resume", "S1"}, w.terminal.created[0][2:4])
	assert.True(t, conn.Detached())
	_, connected := live.Conns.Get("r1")
	assert.False(t, connected)
	view, showing := live.Attached.Get("r1")
	assert.True(t, showing)
	assert.Equal(t, "S1", view.Template.Session)
	assert.Equal(t, agent.SurfaceTerminal, live.Surfaces.Get("r1"))
	_, running := live.Table.ByRunner("r1")
	assert.True(t, running)
}

func TestThreadsSetSurface_KeepsTheAPIProcessWhenTheConversationHasNotTurned(t *testing.T) {
	w := newWorld(t)
	conn := w.liveUnturnedAPIRunner(t, "t1")

	got, err := w.agent.ThreadEditor.SetSurface(t.Context(), "t1", agent.SurfaceTerminal)

	require.NoError(t, err)
	assert.Empty(t, got)
	assert.Empty(t, w.terminal.created)
	assert.False(t, conn.Detached())
}

func TestThreadsSetSurface_RefusesTheNativeViewWhileATurnRuns(t *testing.T) {
	w := newWorld(t)
	conn := w.liveAPIRunner(t, "t1")
	agent.StagesOf(w.agent).Live.Running.Begin("t1")

	_, err := w.agent.ThreadEditor.SetSurface(t.Context(), "t1", agent.SurfaceTerminal)

	require.ErrorIs(t, err, record.ErrBusy)
	assert.False(t, conn.Detached())
}

func TestSpawnLifecycle_SpawningForAThreadThatDoesNotExistFails(t *testing.T) {
	w := newWorld(t)

	_, err := agent.StagesOf(w.agent).Spawner.Spawn(t.Context(), "gone", claude, step.Input{})

	require.Error(t, err)
	assert.Empty(t, w.terminal.created)
}

func TestPromptStages_PromptSentRightAfterConstructionReachesTheTerminal(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	stages := agent.StagesOf(w.agent)
	require.NoError(t, stages.Live.Table.Add(model.Runner{
		ID: "r1", ProviderID: claude, TerminalSession: "s1", CurrentChatID: "t1",
		LaunchPermissionLevel: setting.PermissionLevels()[2],
	}))

	_, err := stages.Prompt.Send(t.Context(), "t1", "second", promptRequestID)

	require.NoError(t, err)
	assert.Contains(t, w.terminal.wrote("s1"), "second")
}

func TestPromptStages_WithoutALiveRunnerThePromptIsRefused(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	_, err := agent.StagesOf(w.agent).Prompt.Send(t.Context(), "t1", "second", promptRequestID)

	require.Error(t, err)
}

func TestReviveLauncher_ADormantThreadRevivesItsLastProvider(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	record := modelrecord.Record{ID: "t1", ProviderID: claude}

	providerID, launch, err := agent.StagesOf(w.agent).Revive.Target(t.Context(), record, "")

	require.NoError(t, err)
	assert.True(t, launch)
	assert.Equal(t, claude, providerID)
}

func TestReviveLauncher_ALiveThreadWithNoStagedProviderLaunchesNothing(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	stages := agent.StagesOf(w.agent)
	require.NoError(t, stages.Live.Table.Add(model.Runner{ID: "r1", ProviderID: claude, CurrentChatID: "t1"}))

	_, launch, err := stages.Revive.Target(t.Context(), modelrecord.Record{ID: "t1", ProviderID: claude}, "")

	require.NoError(t, err)
	assert.False(t, launch)
}

func TestReviveLauncher_LaunchingADormantThreadSpawnsItsProviderWithTheChosenSelection(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	stages := agent.StagesOf(w.agent)
	record, err := stages.Records.Get(t.Context(), "t1")
	require.NoError(t, err)
	hold, ctx, err := stages.Live.Holds.Acquire(t.Context(), "t1")
	require.NoError(t, err)
	defer hold.Release()

	submission, err := stages.Revive.Launch(ctx, hold, record, claude, revive.Request{
		RequestID: promptRequestID, Text: "carry on", Selection: &selection.Selection{Model: "sonnet", Effort: "high"},
	})

	require.NoError(t, err)
	assert.Equal(t, "session-1", submission.TerminalSessionID)
	require.Len(t, w.terminal.created, 1)
	argv := strings.Join(w.terminal.created[0], " ")
	assert.Contains(t, argv, "sonnet")
	assert.Contains(t, argv, "high")
}

func TestFeedSnapshot_FollowsTheRecordAfterItIsEdited(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	_, err := w.agent.Feed.Snapshot(t.Context(), "t1")
	require.NoError(t, err)

	require.NoError(t, w.agent.ThreadEditor.SetPermissionLevel(t.Context(), "t1", "trusted"))

	snap, err := w.agent.Feed.Snapshot(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, "trusted", snap.Record.PermissionLevel)
	assert.True(t, snap.Record.PermissionLevelExplicit)
}

func TestFeedSnapshot_RefusesAThreadAfterItIsDeleted(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	_, err := w.agent.Feed.Snapshot(t.Context(), "t1")
	require.NoError(t, err)

	_, err = w.agent.ThreadEditor.Delete(t.Context(), "t1")
	require.NoError(t, err)

	_, err = w.agent.Feed.Snapshot(t.Context(), "t1")
	require.Error(t, err)
}

func TestFeedSubscribe_ReceivesARowFrameAfterATranscriptWrite(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	frames, err := w.agent.Feed.Subscribe(ctx, "t1", 0, 1000)
	require.NoError(t, err)
	for frameValue := range frames {
		if frameValue.Type == frame.Ready {
			break
		}
	}
	row, err := ledger.NewRow(ledger.KindMove, "", "", runner.Move{Phase: runner.MoveRequested, RequestID: requestID})
	require.NoError(t, err)

	_, _, err = w.ledger.Append(ctx, "t1", row)

	require.NoError(t, err)
	frameValue := <-frames
	for frameValue.Type == frame.Live {
		frameValue = <-frames
	}
	assert.Equal(t, frame.Row, frameValue.Type)
	require.NotNil(t, frameValue.Row)
	assert.Equal(t, ledger.KindMove, frameValue.Row.Kind)
}

func TestFeedTelemetryOnSurface(t *testing.T) {
	tests := []struct {
		name    string
		surface string
		want    bool
	}{
		{name: "chat surface carries telemetry", surface: agent.SurfaceChat, want: true},
		{name: "terminal surface carries none", surface: agent.SurfaceTerminal, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld(t)
			_, err := w.agent.ThreadEditor.Create(t.Context(), agent.ThreadSpec{
				ID: "t1", SpaceID: spaceID, Folder: folderKey, Prompt: "hello", ProviderID: "codex", Surface: tt.surface,
			})
			require.NoError(t, err)

			assert.Equal(t, tt.want, w.agent.Feed.TelemetryOnSurface(t.Context(), "t1"))
		})
	}
}

func TestRunsSend_RefusesARequestIDThatIsNotAUUID(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	_, err := w.agent.Runs.Send(t.Context(), "t1", "hi", "r1", "", nil)

	require.Error(t, err)
}

func TestRunsSend_LaunchesARunnerForAThreadWithoutOne(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	submission, err := w.agent.Runs.Send(t.Context(), "t1", "hi", uuid.NewString(), "", nil)

	require.NoError(t, err)
	assert.NotEmpty(t, submission.RunnerID)
	require.NoError(t, w.agent.Runs.Stop(t.Context(), "t1"))
}

func TestRunsRetract_RefusesAPromptThatWasNeverSent(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	_, err := w.agent.Runs.Retract(t.Context(), "t1", "r1")

	require.Error(t, err)
}

func TestRunsAnswer_RefusesWhenNothingIsWaiting(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	choice := w.agent.Runs.Answer(t.Context(), "t1", "c1", []string{"yes"}, "", nil)
	wait := w.agent.Runs.AnswerTerminalWait(t.Context(), "t1", "a1")

	require.ErrorIs(t, choice, agent.ErrNotWaiting)
	assert.ErrorIs(t, wait, agent.ErrNoPromptWaiting)
}

func TestRunsStopAndKill_LeaveAnIdleThreadAlone(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	require.NoError(t, w.agent.Runs.Stop(t.Context(), "t1"))
	require.NoError(t, w.agent.Runs.Kill(t.Context(), "t1"))
}

func TestRunsStopShell_RefusesAShellThatIsNotRunning(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	err := w.agent.Runs.StopShell(t.Context(), "t1", "sh1")

	require.Error(t, err)
}

func TestRunsResume_LaunchesARunnerThatStopEnds(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	runnerID, err := w.agent.Runs.Resume(t.Context(), "t1")

	require.NoError(t, err)
	assert.NotEmpty(t, runnerID)
	require.NoError(t, w.agent.Runs.Stop(t.Context(), "t1"))
}

func TestRunsSwitch_RefusesAnUnknownProvider(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	_, err := w.agent.Runs.Switch(t.Context(), "t1", "nope", agent.SurfaceChat)

	require.Error(t, err)
}

func TestRunsCompact_RefusesWithoutALiveProviderSession(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	err := w.agent.Runs.Compact(t.Context(), "t1")

	require.Error(t, err)
}

func TestRunsViewedAndUnviewed_TrackAThreadsViewers(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	w.agent.Runs.Viewed("t1")
	w.agent.Runs.Unviewed(t.Context(), "t1")

	require.NoError(t, w.agent.Runs.Stop(t.Context(), "t1"))
}

func TestRunsSend_ARepeatedRequestIDReturnsTheFirstSubmission(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	key := uuid.NewString()

	first, err := w.agent.Runs.Send(t.Context(), "t1", "hi", key, "", nil)
	require.NoError(t, err)
	again, againErr := w.agent.Runs.Send(t.Context(), "t1", "hi", key, "", nil)

	require.NoError(t, againErr)
	assert.Equal(t, first, again)
	require.NoError(t, w.agent.Runs.Stop(t.Context(), "t1"))
}

func TestRunsMethods_RefuseAThreadThatDoesNotExist(t *testing.T) {
	tests := []struct {
		name string
		call func(runs run.Run) error
	}{
		{"send", func(runs run.Run) error {
			_, err := runs.Send(context.Background(), "nope", "hi", uuid.NewString(), "", nil)
			return err
		}},
		{"resume", func(runs run.Run) error {
			_, err := runs.Resume(context.Background(), "nope")
			return err
		}},
		{"compact", func(runs run.Run) error {
			return runs.Compact(context.Background(), "nope")
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)

			require.Error(t, tc.call(w.agent.Runs))
		})
	}
}

func TestRunsSend_ATurnInProgressTakesTheNextPromptOnTheRunningCLI(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	require.NoError(t, agent.StagesOf(w.agent).Live.Table.Add(model.Runner{
		ID: "r1", ProviderID: claude, TerminalSession: "s1", CurrentChatID: "t1",
		LaunchPermissionLevel: setting.PermissionLevels()[2],
	}))
	w.busy(t, "t1")

	requestID := uuid.NewString()

	submission, err := w.agent.Runs.Send(t.Context(), "t1", "then say hi", requestID, "", nil)

	require.NoError(t, err)
	assert.Equal(t, "r1", submission.RunnerID)
	assert.Contains(t, w.terminal.wrote("s1"), "then say hi")
	_, retractErr := w.agent.Runs.Retract(t.Context(), "t1", requestID)
	var refusal *problem.Error
	require.ErrorAs(t, retractErr, &refusal)
	assert.Equal(t, problem.PromptWithProvider, refusal.Code)
}

func TestRunsRetract_TakesBackAPromptBeforeTheCLIReceivesIt(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	requestID := uuid.NewString()
	_, err := w.agent.Runs.Send(t.Context(), "t1", "one", requestID, "", nil)
	require.NoError(t, err)

	got, err := w.agent.Runs.Retract(t.Context(), "t1", requestID)

	require.NoError(t, err)
	assert.Equal(t, agent.RetractResult{State: "retracted", Text: "one"}, got)
}

func (w world) requestPreparedMove(
	t *testing.T,
	id string,
) {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindMove, "", "", runner.Move{
		Phase: runner.MoveRequested, RequestID: requestID, To: targetKey, Prepare: "git.cut",
		PrepareValues: `{"a":1}`, Owner: "git",
	})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), id, row)
	require.NoError(t, err)
}

func TestDueMovesPark_AppliesWithTheNoteOnceTheFolderIsReady(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.requestPreparedMove(t, "t1")
	require.NoError(t, w.agent.DueMoves.Park(t.Context(), "t1", requestID, "kept"))

	require.NoError(t, w.agent.ThreadRelocator.ApplyMove(t.Context(), "t1", requestID, "kept"))

	state, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	_, open := state.PendingMove()
	assert.False(t, open)
	assert.Contains(t, state.MoveNote(), "kept")
}

type recordedFail struct {
	kind   operation.Kind
	label  string
	thread thread.ID
	cause  error
}

type recordedDismiss struct {
	kind   operation.Kind
	thread thread.ID
}

type fakeParkedOperations struct {
	fails      []recordedFail
	dismisses  []recordedDismiss
	dismissErr error
}

func (f *fakeParkedOperations) Fail(
	_ context.Context,
	kind operation.Kind,
	label string,
	threadID thread.ID,
	cause error,
) error {
	f.fails = append(f.fails, recordedFail{kind: kind, label: label, thread: threadID, cause: cause})
	return nil
}

func (f *fakeParkedOperations) Dismiss(
	_ context.Context,
	kind operation.Kind,
	threadID thread.ID,
) error {
	f.dismisses = append(f.dismisses, recordedDismiss{kind: kind, thread: threadID})
	return f.dismissErr
}

func importedThread() agent.ImportedThread {
	return agent.ImportedThread{
		ID:                      "old",
		Space:                   spaceID,
		Placement:               folder.Placement{Folder: folderKey, ParentThread: "parent", Order: 2},
		Title:                   "Old chat",
		TitleLocked:             true,
		CreatedAt:               time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		Cwd:                     "/old/cwd",
		ProviderID:              claude,
		Model:                   "opus",
		Effort:                  "high",
		PermissionLevel:         "plan",
		PermissionLevelExplicit: true,
		Surface:                 agent.SurfaceChat,
	}
}

func TestImporterPut_StoresTheRecordAndItsPlacement(t *testing.T) {
	w := newWorld(t)
	imported := importedThread()

	err := w.agent.Importer.Put(t.Context(), imported)

	require.NoError(t, err)
	record, err := w.agent.ThreadReader.Get(t.Context(), "old")
	require.NoError(t, err)
	assert.Equal(t, agent.Thread{
		ID:                      "old",
		SpaceID:                 spaceID,
		Title:                   "Old chat",
		TitleLocked:             true,
		CreatedAt:               imported.CreatedAt,
		Cwd:                     "/old/cwd",
		ProviderID:              claude,
		Model:                   "opus",
		Effort:                  "high",
		PermissionLevel:         "plan",
		PermissionLevelExplicit: true,
		Surface:                 agent.SurfaceChat,
		State:                   "ready",
	}, record)
	assert.Equal(t, []placed{{thread: "old", placement: imported.Placement}}, w.placement.placed)
}

func TestImporterPut_IsIdempotent(t *testing.T) {
	w := newWorld(t)
	require.NoError(t, w.agent.Importer.Put(t.Context(), importedThread()))

	err := w.agent.Importer.Put(t.Context(), importedThread())

	require.NoError(t, err)
	assert.Len(t, w.placement.placed, 1)
}

func TestImporterPut_RefusesAnUnknownSurface(t *testing.T) {
	w := newWorld(t)
	imported := importedThread()
	imported.Surface = "voice"

	err := w.agent.Importer.Put(t.Context(), imported)

	require.ErrorContains(t, err, "unknown surface")
}

func TestImporterMintOwner_StartsAReadyThreadInTheFolderAndIsIdempotent(t *testing.T) {
	w := newWorld(t)
	owner := agent.ImportedOwner{ID: "owner-w1", Space: spaceID, Folder: folderKey}

	require.NoError(t, w.agent.Importer.MintOwner(t.Context(), owner))
	require.NoError(t, w.agent.Importer.MintOwner(t.Context(), owner))

	record, err := w.agent.ThreadReader.Get(t.Context(), "owner-w1")
	require.NoError(t, err)
	assert.Equal(t, "ready", record.State)
	assert.Equal(t, folderDir, record.Cwd)
	assert.Equal(t, []placed{{thread: "owner-w1", placement: folder.Placement{Folder: folderKey}}}, w.placement.placed)
}

func TestRecoverRun_LeavesAPendingThreadWithoutAnOpenCreateAlone(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	require.NoError(t, w.agent.Recover.Run(t.Context()))

	got, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, "pending", got.State)
}

func TestRecoverRun_IsIdempotent(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	require.NoError(t, w.agent.Recover.Run(t.Context()))
	first, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)
	require.NoError(t, w.agent.Recover.Run(t.Context()))
	second, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)

	assert.Equal(t, first, second)
}

func TestRecoverRun_FailsAPendingThreadWithAnOpenCreateKeepingThePrompt(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.operations.setOpen("t1")

	require.NoError(t, w.agent.Recover.Run(t.Context()))

	got, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, "failed", got.State)
	assert.Equal(t, "hello", got.Prompt)
	assert.NotEmpty(t, got.Reason)
}

func TestRecoverRun_NeverMintsAThreadOnlyAnOperationNames(t *testing.T) {
	w := newWorld(t)
	w.operations.setOpen("never-minted")

	require.NoError(t, w.agent.Recover.Run(t.Context()))

	_, err := w.agent.ThreadReader.Get(t.Context(), "never-minted")
	require.Error(t, err)
}

func TestRecoverRun_ARepeatAfterAFailureChangesNothing(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.operations.setOpen("t1")
	require.NoError(t, w.agent.Recover.Run(t.Context()))
	first, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)

	require.NoError(t, w.agent.Recover.Run(t.Context()))

	second, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, first, second)
}

func TestRecoverRun_ClearsTheParkedSaveReportOfEveryThread(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.create(t, "t2")

	require.NoError(t, w.agent.Recover.Run(t.Context()))

	assert.ElementsMatch(t, []recordedDismiss{
		{kind: "thread.save", thread: "t1"},
		{kind: "thread.save", thread: "t2"},
	}, w.parked.dismisses)
}

func TestRecoverRun_DeletesALeftoverMCPConfigCarryingABearerToken(t *testing.T) {
	w := newWorld(t)
	leftover := filepath.Join(paths.RunnerDir(w.home, "t1", "r1", "claude"), "mcp.json")
	require.NoError(t, os.MkdirAll(filepath.Dir(leftover), 0o700))
	require.NoError(t, os.WriteFile(leftover, []byte(`{"Authorization":"Bearer secret"}`), 0o600))

	require.NoError(t, w.agent.Recover.Run(t.Context()))

	require.NoFileExists(t, leftover)
}

func TestRecoverRun_AppliesAMoveThatWasLeftPending(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.requestMove(t)

	require.NoError(t, w.agent.Recover.Run(t.Context()))

	require.Eventually(t, func() bool {
		got, err := w.agent.ThreadReader.Get(t.Context(), "t1")
		return err == nil && got.Cwd == targetDir
	}, 5*time.Second, 10*time.Millisecond)
}

func TestLedgerSubscriber_TheThreadWorksFromATurnStartUntilItEnds(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	started, err := modelledger.NewRow(modelledger.KindTurnStarted, "T-1", "", session.TurnStarted{RequestID: requestID})
	require.NoError(t, err)
	ended, err := modelledger.NewRow(modelledger.KindTurnEnded, "T-1", "", ledgerturn.Ended{Status: string(prompt.TurnStatusDone)})
	require.NoError(t, err)
	assert.False(t, w.agent.ThreadReader.IsWorking("t1"))

	_, _, err = w.ledger.Append(t.Context(), "t1", started)
	require.NoError(t, err)
	assert.True(t, w.agent.ThreadReader.IsWorking("t1"))
	_, _, err = w.ledger.Append(t.Context(), "t1", ended)
	require.NoError(t, err)

	assert.False(t, w.agent.ThreadReader.IsWorking("t1"))
}

func TestLedgerSubscriber_AWorkingThreadIsNotDeletedWhileItsSubtreeWorks(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	started, err := modelledger.NewRow(modelledger.KindTurnStarted, "T-1", "", session.TurnStarted{RequestID: requestID})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), "t1", started)
	require.NoError(t, err)

	_, err = w.agent.ThreadEditor.Delete(t.Context(), "t1")

	require.Error(t, err)
	_, getErr := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, getErr)
}

func TestLedgerSubscriber_ATurnStartAndEndEachAnnounceTheThreadChanged(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	started, err := modelledger.NewRow(modelledger.KindTurnStarted, "T-1", "", session.TurnStarted{RequestID: requestID})
	require.NoError(t, err)
	ended, err := modelledger.NewRow(modelledger.KindTurnEnded, "T-1", "", ledgerturn.Ended{Status: string(prompt.TurnStatusDone)})
	require.NoError(t, err)

	before := w.announced(t, "t1")
	_, _, err = w.ledger.Append(t.Context(), "t1", started)
	require.NoError(t, err)
	afterStart := w.announced(t, "t1")
	_, _, err = w.ledger.Append(t.Context(), "t1", ended)
	require.NoError(t, err)

	assert.Equal(t, []event.Name{event.ThreadChanged}, afterStart[len(before):])
	assert.Equal(t, []event.Name{event.ThreadChanged, event.ThreadChanged}, w.announced(t, "t1")[len(before):])
	var blank int
	require.NoError(t, w.db.QueryRowContext(t.Context(), "SELECT count(*) FROM fake_outbox WHERE target = ? AND name = ? AND (id IS NULL OR id = '')", "t1", event.ThreadChanged).Scan(&blank))
	assert.Zero(t, blank, "every announced change carries the id a subscriber keys its delivery by")
}

func TestLedgerSubscriber_AMoveRequestedWhileTheThreadWorksAppliesWhenTheTurnEnds(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	started, err := modelledger.NewRow(modelledger.KindTurnStarted, "T-1", "", session.TurnStarted{RequestID: requestID})
	require.NoError(t, err)
	ended, err := modelledger.NewRow(modelledger.KindTurnEnded, "T-1", "", ledgerturn.Ended{Status: string(prompt.TurnStatusDone)})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), "t1", started)
	require.NoError(t, err)
	w.requestMove(t)

	_, _, err = w.ledger.Append(t.Context(), "t1", ended)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		got, getErr := w.agent.ThreadReader.Get(t.Context(), "t1")
		return getErr == nil && got.Cwd == targetDir
	}, 5*time.Second, 10*time.Millisecond)
}

func TestLedgerSubscriber_AnAnnouncedChangeAlreadyShowsTheNewWorkingState(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	started, err := modelledger.NewRow(modelledger.KindTurnStarted, "T-1", "", session.TurnStarted{RequestID: requestID})
	require.NoError(t, err)
	ended, err := modelledger.NewRow(modelledger.KindTurnEnded, "T-1", "", ledgerturn.Ended{Status: string(prompt.TurnStatusDone)})
	require.NoError(t, err)
	var seen []bool
	hook := func(fact event.Fact) {
		if fact.Name == event.ThreadChanged {
			seen = append(seen, w.agent.ThreadReader.IsWorking("t1"))
		}
	}
	w.onEmit.Store(&hook)

	_, _, err = w.ledger.Append(t.Context(), "t1", started)
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), "t1", ended)
	require.NoError(t, err)

	assert.Equal(t, []bool{true, false}, seen)
}

var (
	_ threadview.Working    = threadservice.Reader(nil)
	_ structure.ReadThreads = threadservice.Reader(nil)
	_ lsp.Threads           = threadservice.Reader(nil)

	_ structure.DeleteThreads   = threadservice.Reader(nil)
	_ structure.SpaceThreads    = threadservice.Reader(nil)
	_ reconcile.BootOpDeletions = threadservice.Reader(nil)
)

func (w world) requestMove(
	t *testing.T,
) {
	t.Helper()
	order := 3
	row, err := modelledger.NewRow(modelledger.KindMove, "", "", runner.Move{
		Phase: runner.MoveRequested, RequestID: requestID, To: targetKey, ParentID: "parent", Order: &order, ToDir: targetDir,
	})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), "t1", row)
	require.NoError(t, err)
}

func TestThreadsCreate_StoresAPendingThreadWhereItsFolderIs(t *testing.T) {
	w := newWorld(t)

	record := w.create(t, "t1")

	assert.Equal(t, "pending", record.State)
	assert.Equal(t, folderDir, record.Cwd)
	assert.Equal(t, []placed{{thread: "t1", placement: folder.Placement{Folder: folderKey}}}, w.placement.placed)
}

func TestThreadsSetSelection_StoresTheModelAndEffort(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	require.NoError(t, w.agent.ThreadEditor.SetSelection(t.Context(), "t1", "opus", "high"))

	got, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, "opus", got.Model)
	assert.Equal(t, "high", got.Effort)
	require.Error(t, w.agent.ThreadEditor.SetSelection(t.Context(), "nope", "opus", "high"))
}

func (w world) afterATurn(
	t *testing.T,
	id string,
) {
	t.Helper()
	started, err := modelledger.NewRow(modelledger.KindTurnStarted, "T-1", "", session.TurnStarted{RequestID: requestID})
	require.NoError(t, err)
	ended, err := modelledger.NewRow(modelledger.KindTurnEnded, "T-1", "", ledgerturn.Ended{Status: string(prompt.TurnStatusDone)})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), id, started, ended)
	require.NoError(t, err)
}

func (w world) markers(
	t *testing.T,
	id string,
) (
	got []session.Marker,
) {
	t.Helper()
	rows, err := w.ledger.Read(t.Context(), id, 0, 100)
	require.NoError(t, err)
	for _, row := range rows {
		if row.Kind != modelledger.KindMarker {
			continue
		}
		body, err := modelledger.DecodeBody[session.Marker](row)
		require.NoError(t, err)
		got = append(got, body)
	}
	return got
}

func TestThreadsSetSelection_RecordsAMarkerForEachHalfThatChangedAfterATurn(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.afterATurn(t, "t1")

	require.NoError(t, w.agent.ThreadEditor.SetSelection(t.Context(), "t1", "opus", "high"))
	require.NoError(t, w.agent.ThreadEditor.SetSelection(t.Context(), "t1", "opus", "low"))
	require.NoError(t, w.agent.ThreadEditor.SetSelection(t.Context(), "t1", "opus", "low"))

	assert.Equal(t, []session.Marker{
		{Kind: session.MarkerModelChanged, Detail: "opus"},
		{Kind: session.MarkerEffortChanged, Detail: "high"},
		{Kind: session.MarkerEffortChanged, Detail: "low"},
	}, w.markers(t, "t1"))
}

func TestThreadsSetSelection_RecordsNoMarkerBeforeTheFirstTurn(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	require.NoError(t, w.agent.ThreadEditor.SetSelection(t.Context(), "t1", "opus", "high"))

	assert.Empty(t, w.markers(t, "t1"))
}

func TestThreadsGet_ReturnsTheStoredThread(t *testing.T) {
	w := newWorld(t)
	created := w.create(t, "t1")

	got, err := w.agent.ThreadReader.Get(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, created.ID, got.ID)
	_, missing := w.agent.ThreadReader.Get(t.Context(), "nope")
	require.Error(t, missing)
}

func TestThreadsList_ReturnsTheThreadsOfOneSpace(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.create(t, "t2")

	listed, err := w.agent.ThreadReader.List(t.Context(), spaceID)
	other, otherErr := w.agent.ThreadReader.List(t.Context(), "other")

	require.NoError(t, err)
	require.NoError(t, otherErr)
	assert.Len(t, listed, 2)
	assert.Empty(t, other)
}

func TestThreadsRename_SetsTheTitle(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	require.NoError(t, w.agent.ThreadEditor.Rename(t.Context(), "t1", "New title", "user"))

	got, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, "New title", got.Title)
}

func TestThreadsDelete_RemovesTheSubtreeAndRefusesNothingIdle(t *testing.T) {
	w := newWorld(t)
	w.create(t, "root")
	w.create(t, "child")
	w.subtrees["root"] = []string{"root", "child"}

	ids, err := w.agent.ThreadEditor.Delete(t.Context(), "root")

	require.NoError(t, err)
	assert.Equal(t, []string{"root", "child"}, ids)
	_, rootErr := w.agent.ThreadReader.Get(t.Context(), "root")
	_, childErr := w.agent.ThreadReader.Get(t.Context(), "child")
	require.Error(t, rootErr)
	require.Error(t, childErr)
}

func TestThreadsApplyMove_PlacesTheThreadAndSetsItsCwd(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.requestMove(t)

	require.NoError(t, w.agent.ThreadRelocator.ApplyMove(t.Context(), "t1", requestID, "note"))

	got, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, targetDir, got.Cwd)
	state, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	_, open := state.PendingMove()
	assert.False(t, open)
}

func TestThreadsApplyMove_AParentThatIsTheFolderPlacesItInThatFolder(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	order := 0
	move := runner.Move{Phase: runner.MoveRequested, RequestID: requestID, To: targetKey, ParentID: targetKey, Order: &order, ToDir: targetDir}
	_, err := w.agent.ThreadRelocator.Move(t.Context(), "t1", move)
	require.NoError(t, err)

	require.NoError(t, w.agent.ThreadRelocator.ApplyMove(t.Context(), "t1", requestID, ""))

	assert.Equal(t, folder.Placement{Folder: targetKey}, w.placement.placed[len(w.placement.placed)-1].placement)
}

func TestThreadsFailMove_ClosesTheRequestAndKeepsTheThreadWhereItIs(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.requestMove(t)

	require.NoError(t, w.agent.ThreadRelocator.FailMove(t.Context(), "t1", requestID, "boom"))

	got, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, folderDir, got.Cwd)
	state, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	_, open := state.PendingMove()
	assert.False(t, open)
}

func TestThreadsFailAndRetry_MoveAThreadThroughFailedAndBackToPending(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	failed, err := w.agent.ThreadEditor.Fail(t.Context(), "t1", "boom")
	require.NoError(t, err)
	retried, retryErr := w.agent.ThreadEditor.Retry(t.Context(), "t1")

	require.NoError(t, retryErr)
	assert.Equal(t, "failed", failed.State)
	assert.Equal(t, "boom", failed.Reason)
	assert.Equal(t, "pending", retried.State)
}

func TestThreadsCreate_RefusesAProviderTheUserDisabled(t *testing.T) {
	w := newWorld(t)
	require.NoError(t, w.preferences.Save(t.Context(), domainagent.ProviderPreference{ProviderID: claude, Disabled: true}))

	_, err := w.agent.ThreadEditor.Create(t.Context(), agent.ThreadSpec{
		ID: "t1", SpaceID: spaceID, Folder: folderKey, ProviderID: claude, Surface: agent.SurfaceChat,
	})

	assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
	_, getErr := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.Error(t, getErr)
}

func TestThreadsSetPermissionLevel(t *testing.T) {
	tests := []struct {
		name    string
		level   string
		wantErr bool
	}{
		{"a level the provider declares", "guarded", false},
		{"a level it does not", "nope", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			w.create(t, "t1")

			err := w.agent.ThreadEditor.SetPermissionLevel(t.Context(), "t1", tc.level)

			assert.Equal(t, tc.wantErr, err != nil)
			got, getErr := w.agent.ThreadReader.Get(t.Context(), "t1")
			require.NoError(t, getErr)
			assert.Equal(t, tc.wantErr, got.PermissionLevel != tc.level)
			assert.Equal(t, !tc.wantErr, got.PermissionLevelExplicit)
		})
	}
}

func TestThreadsSetPermissionLevel_TheLatestChoiceWins(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	require.NoError(t, w.agent.ThreadEditor.SetPermissionLevel(t.Context(), "t1", "guarded"))
	require.NoError(t, w.agent.ThreadEditor.SetPermissionLevel(t.Context(), "t1", "trusted"))

	got, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, "trusted", got.PermissionLevel)
	assert.True(t, got.PermissionLevelExplicit)
}

func TestThreadsSetSurface_SwitchesBetweenChatAndTerminal(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	_, err := w.agent.ThreadEditor.SetSurface(t.Context(), "t1", "terminal")
	require.NoError(t, err)

	got, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, "terminal", got.Surface)
	_, bogusErr := w.agent.ThreadEditor.SetSurface(t.Context(), "t1", "bogus")
	require.Error(t, bogusErr)
}

func TestThreadsStart_MakesAThreadWithoutAQueuedPromptReady(t *testing.T) {
	w := newWorld(t)
	_, err := w.agent.ThreadEditor.Create(t.Context(), agent.ThreadSpec{
		ID: "t1", SpaceID: spaceID, Folder: folderKey, ProviderID: claude, Surface: agent.SurfaceChat,
	})
	require.NoError(t, err)

	started, err := w.agent.ThreadEditor.Start(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, "ready", started.State)
}

func TestThreadsMove_RequestsAMoveThatCancelMoveWithdraws(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	order := 3
	move := runner.Move{Phase: runner.MoveRequested, RequestID: requestID, To: targetKey, ParentID: "parent", Order: &order, ToDir: targetDir}

	quiet, err := w.agent.ThreadRelocator.Move(t.Context(), "t1", move)
	require.NoError(t, err)
	state, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	_, requested := state.PendingMove()
	require.NoError(t, w.agent.ThreadRelocator.CancelMove(t.Context(), "t1", "withdrawn"))
	state, err = w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	_, stillOpen := state.PendingMove()

	assert.True(t, quiet)
	assert.True(t, requested)
	assert.False(t, stillOpen)
}

type creatingStarter interface {
	Create(ctx context.Context, spec agent.ThreadSpec) (agent.Thread, error)
	Start(ctx context.Context, id string) (agent.Thread, error)
	Fail(ctx context.Context, id, reason string) (agent.Thread, error)
}

type retrier interface {
	Retry(ctx context.Context, id string) (agent.Thread, error)
}

type deleter interface {
	Delete(ctx context.Context, id string) ([]string, error)
}

type mover interface {
	Move(ctx context.Context, id string, move runner.Move) (bool, error)
}

type moveEnder interface {
	ApplyMove(ctx context.Context, id, requestID, note string) error
	FailMove(ctx context.Context, id, requestID, reason string) error
}

func TestThreads_SatisfyTheConsumerSideInterfacesOfTheFlows(t *testing.T) {
	w := newWorld(t)

	var (
		_ creatingStarter = w.agent.ThreadEditor
		_ retrier         = w.agent.ThreadEditor
		_ deleter         = w.agent.ThreadEditor
		_ mover           = w.agent.ThreadRelocator
		_ moveEnder       = w.agent.ThreadRelocator
	)
}

func TestThreadsSetSurface_GoesToTerminalAndBackToChat(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	_, err := w.agent.ThreadEditor.SetSurface(t.Context(), "t1", agent.SurfaceTerminal)
	require.NoError(t, err)
	mid, midErr := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, midErr)
	_, chatErr := w.agent.ThreadEditor.SetSurface(t.Context(), "t1", agent.SurfaceChat)
	require.NoError(t, chatErr)
	end, endErr := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, endErr)

	assert.Equal(t, agent.SurfaceTerminal, mid.Surface)
	assert.Equal(t, agent.SurfaceChat, end.Surface)
}

func TestThreadsCreate_AnExistingIDIsNotStoredTwice(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	w.create(t, "t1")

	listed, err := w.agent.ThreadReader.List(t.Context(), spaceID)
	require.NoError(t, err)
	assert.Len(t, listed, 1)
}

func TestThreadsRename_RefusesAMissingThread(t *testing.T) {
	w := newWorld(t)

	err := w.agent.ThreadEditor.Rename(t.Context(), "nope", "title", "user")

	require.Error(t, err)
}

func TestThreadsSetSurface_AnswersTheLiveTerminalSession(t *testing.T) {
	tests := []struct {
		name     string
		surface  string
		attached string
		want     string
	}{
		{name: "runner terminal", surface: agent.SurfaceTerminal, want: "term-runner"},
		{name: "attached view wins", surface: agent.SurfaceTerminal, attached: "term-attached", want: "term-attached"},
		{name: "chat has none", surface: agent.SurfaceChat},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			w.create(t, "t1")
			w.liveTerminalRunner(t, tc.attached)

			got, err := w.agent.ThreadEditor.SetSurface(t.Context(), "t1", tc.surface)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func (w world) liveTerminalRunner(
	t *testing.T,
	attached string,
) {
	t.Helper()
	live := agent.StagesOf(w.agent).Live
	require.NoError(t, live.Table.Add(model.Runner{
		ID: "r1", ProviderID: claude, CurrentChatID: "t1", TerminalSession: "term-runner",
	}))
	if attached == "" {
		return
	}
	live.Attached.Set("r1", binding.AttachedView[*spawn.AliasDescriptor]{TerminalSessionID: attached})
}

func TestThreadsSetSurface_WithoutALiveRunnerAnswersNoSession(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	got, err := w.agent.ThreadEditor.SetSurface(t.Context(), "t1", agent.SurfaceTerminal)

	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestThreadsIsWorking_IsFalseForAThreadNoTurnRuns(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	assert.False(t, w.agent.ThreadReader.IsWorking("t1"))
	assert.False(t, w.agent.ThreadReader.IsWorking("unknown"))
}

func TestThreadsCwd_IsTheDirectoryTheThreadWorksIn(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	cwd, err := w.agent.ThreadReader.Cwd(t.Context(), "t1")
	_, missing := w.agent.ThreadReader.Cwd(t.Context(), "nope")

	require.NoError(t, err)
	assert.Equal(t, folderDir, cwd)
	require.Error(t, missing)
}

func TestThreadsSnapshot_ListsTheThreadsOfOneSpaceWithTheOffsetOfTheirStream(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.create(t, "t2")

	threads, offset, err := w.agent.ThreadReader.Snapshot(t.Context(), spaceID)
	other, _, otherErr := w.agent.ThreadReader.Snapshot(t.Context(), "other")

	require.NoError(t, err)
	require.NoError(t, otherErr)
	assert.Len(t, threads, 2)
	assert.Equal(t, int64(offsetSeq), offset)
	assert.Empty(t, other)
}

func TestThreadsState_ReadsThePhaseOfAThreadAndRefusesOneThatIsGone(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	state, err := w.agent.ThreadReader.State(t.Context(), "t1")
	_, missing := w.agent.ThreadReader.State(t.Context(), "nope")

	require.NoError(t, err)
	require.Error(t, missing)
	assert.Equal(t, "pending", state)
}

func TestThreadsState_ReportsAThreadWithARunningTurnAsRunning(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()
	record, err := w.agent.ExtensionThreads.Create(t.Context(), owner, threadview.Spec{SpaceID: spaceID, Folder: ownedKey})
	require.NoError(t, err)
	w.busy(t, record.String())

	state, err := w.agent.ThreadReader.State(t.Context(), record.String())

	require.NoError(t, err)
	assert.Equal(t, "running", state)
}

func TestThreadsDeleted_TellsAThreadThatWasDeletedFromOneThatNeverExisted(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	live, liveErr := w.agent.ThreadReader.Deleted(t.Context(), "t1")
	require.NoError(t, liveErr)
	_, deleteErr := w.agent.ThreadEditor.Delete(t.Context(), "t1")
	require.NoError(t, deleteErr)

	gone, goneErr := w.agent.ThreadReader.Deleted(t.Context(), "t1")
	never, neverErr := w.agent.ThreadReader.Deleted(t.Context(), "nope")

	require.NoError(t, goneErr)
	require.NoError(t, neverErr)
	assert.False(t, live)
	assert.True(t, gone)
	assert.False(t, never)
}

func TestThreadsStop_StopsTheRunOfAThread(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	_, err := w.agent.Runs.Send(t.Context(), "t1", "hi", uuid.NewString(), "", nil)
	require.NoError(t, err)

	require.NoError(t, w.agent.ThreadEditor.Stop(t.Context(), "t1"))

	assert.False(t, w.agent.ThreadReader.IsWorking("t1"))
}

const (
	owner      = extension.ID("owner")
	ownedKey   = folder.Key("repo")
	branchKey  = folder.Key("branch")
	prepareFor = "cut"
)

var (
	_ extthread.Reader  = extensionservice.Threads(nil)
	_ extthread.Creator = extensionservice.Threads(nil)
	_ extthread.Poster  = extensionservice.Threads(nil)
	_ extthread.Mover   = extensionservice.Threads(nil)
	_ extthread.Deleter = extensionservice.Threads(nil)
)

func (w world) ownedFolders() {
	w.owned.ids = map[folder.Key]string{ownedKey: folderKey, branchKey: targetKey}
	w.owned.keys = map[string]folder.Key{targetKey: branchKey}
}

func (w world) busy(
	t *testing.T,
	id string,
) {
	t.Helper()
	started, err := modelledger.NewRow(modelledger.KindTurnStarted, "T-1", "", session.TurnStarted{RequestID: requestID})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), id, started)
	require.NoError(t, err)
}

func TestExtensionThreadsCreate_StartsAReadyThreadInTheOwnedFolder(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()
	spec := threadview.Spec{SpaceID: spaceID, Folder: ownedKey, Provider: claude}

	id, err := w.agent.ExtensionThreads.Create(t.Context(), owner, spec)

	require.NoError(t, err)
	record, err := w.agent.ThreadReader.Get(t.Context(), id.String())
	require.NoError(t, err)
	assert.Equal(t, "ready", record.State)
	assert.Equal(t, claude, record.ProviderID)
	assert.Equal(t, folderDir, record.Cwd)
	assert.Equal(t, []placed{{thread: id, placement: folder.Placement{Folder: folderKey}}}, w.placement.placed)
}

func TestExtensionThreadsCreate_RefusesAFolderTheExtensionDoesNotOwn(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()

	_, err := w.agent.ExtensionThreads.Create(t.Context(), owner, threadview.Spec{SpaceID: spaceID, Folder: "elsewhere"})

	require.ErrorIs(t, err, errNotOwned)
	listed, listErr := w.agent.ThreadReader.List(t.Context(), spaceID)
	require.NoError(t, listErr)
	assert.Empty(t, listed)
}

func TestExtensionThreadsGet_ReadsTheThreadTheLedgerAndItsMove(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()
	w.create(t, "t1")
	w.threadsAt.at = map[thread.ID]string{"t1": folderKey}
	started, err := modelledger.NewRow(modelledger.KindTurnStarted, "T-1", "", session.TurnStarted{RequestID: requestID})
	require.NoError(t, err)
	ended, err := modelledger.NewRow(modelledger.KindTurnEnded, "T-1", "", ledgerturn.Ended{Status: string(prompt.TurnStatusDone)})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), "t1", started, ended)
	require.NoError(t, err)
	w.requestMove(t)

	info, err := w.agent.ExtensionThreads.Get(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, thread.ID("t1"), info.ID)
	assert.Equal(t, spaceID, info.SpaceID)
	assert.Equal(t, folderKey, info.FolderID)
	assert.Equal(t, claude, info.Provider)
	assert.Equal(t, threadview.Pending, info.State)
	assert.Equal(t, branchKey, info.PendingMove)
	require.NotNil(t, info.LastTurn)
	assert.Equal(t, threadview.Turn{ID: "T-1", Status: threadview.TurnDone}, *info.LastTurn)
}

func TestExtensionThreadsGet_ReportsAWorkingThreadAsRunning(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()
	record, err := w.agent.ExtensionThreads.Create(t.Context(), owner, threadview.Spec{SpaceID: spaceID, Folder: ownedKey})
	require.NoError(t, err)
	w.busy(t, record.String())

	info, err := w.agent.ExtensionThreads.Get(t.Context(), record)

	require.NoError(t, err)
	assert.Equal(t, threadview.Running, info.State)
	require.NotNil(t, info.LastTurn)
	assert.Equal(t, threadview.TurnRunning, info.LastTurn.Status)
}

func TestExtensionThreadsGet_ReportsWhyAMoveFailed(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()
	w.create(t, "t1")
	w.requestMove(t)
	require.NoError(t, w.agent.ThreadRelocator.FailMove(t.Context(), "t1", requestID, "boom"))

	info, err := w.agent.ExtensionThreads.Get(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, "boom", info.MoveFailed)
	assert.Empty(t, info.PendingMove)
}

func TestExtensionThreadsGet_RefusesAThreadThatDoesNotExist(t *testing.T) {
	w := newWorld(t)

	_, err := w.agent.ExtensionThreads.Get(t.Context(), "nope")

	require.Error(t, err)
}

func TestExtensionThreadsList_ReadsTheThreadsOfTheFolderAndSkipsGoneOnes(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.create(t, "t2")
	w.threadsAt.in = map[folder.Key][]thread.ID{ownedKey: {"t1", "gone", "t2"}}

	infos, err := w.agent.ExtensionThreads.List(t.Context(), owner, spaceID, ownedKey)

	require.NoError(t, err)
	require.Len(t, infos, 2)
	assert.Equal(t, thread.ID("t1"), infos[0].ID)
	assert.Equal(t, thread.ID("t2"), infos[1].ID)
}

func TestExtensionThreadsMove_TheMoveAppliesWhenTheThreadIsQuiet(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()
	w.create(t, "t1")

	err := w.agent.ExtensionThreads.Move(t.Context(), owner, "t1", branchKey, "", nil)

	require.NoError(t, err)
	record, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, targetDir, record.Cwd)
	state, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	_, pending := state.PendingMove()
	assert.False(t, pending)
}

func TestExtensionThreadsMove_AMoveWithAnActionWaitsWithItsOwnerAndValues(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()
	w.create(t, "t1")
	w.busy(t, "t1")
	values := json.RawMessage(`{"branch":"b"}`)

	err := w.agent.ExtensionThreads.Move(t.Context(), owner, "t1", branchKey, prepareFor, values)

	require.NoError(t, err)
	state, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	pending, open := state.PendingMove()
	require.True(t, open)
	assert.Equal(t, targetKey, pending.To)
	assert.Equal(t, prepareFor, pending.Prepare)
	assert.Equal(t, string(values), pending.PrepareValues)
	assert.Equal(t, owner.String(), pending.Owner)
}

func TestExtensionThreadsMove_AMoveWithAnActionMayNameAKeyItsOwnerWillCreate(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()
	w.create(t, "t1")
	w.busy(t, "t1")

	err := w.agent.ExtensionThreads.Move(t.Context(), owner, "t1", "fresh", prepareFor, nil)

	require.NoError(t, err)
	state, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	pending, open := state.PendingMove()
	require.True(t, open)
	assert.Equal(t, owned.ReservedID(folder.ExtensionOwner(owner), spaceID, "fresh"), pending.To)
	info, err := w.agent.ExtensionThreads.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, folder.Key("fresh"), info.PendingMove)
}

func TestExtensionThreadsMove_RefusesAFolderTheExtensionDoesNotOwn(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()
	w.create(t, "t1")

	err := w.agent.ExtensionThreads.Move(t.Context(), owner, "t1", "elsewhere", "", nil)

	require.ErrorIs(t, err, errNotOwned)
}

func TestExtensionThreadsPost_RefusesAThreadThatDoesNotExist(t *testing.T) {
	w := newWorld(t)

	err := w.agent.ExtensionThreads.Post(t.Context(), "nope", "hello")

	require.Error(t, err)
}

func TestExtensionThreadsDelete_RemovesAnIdleThreadAndRefusesAWorkingOne(t *testing.T) {
	w := newWorld(t)
	w.create(t, "idle")
	w.create(t, "working")
	w.busy(t, "working")

	idleErr := w.agent.ExtensionThreads.Delete(t.Context(), "idle")
	workingErr := w.agent.ExtensionThreads.Delete(t.Context(), "working")

	require.NoError(t, idleErr)
	require.Error(t, workingErr)
	_, gone := w.agent.ThreadReader.Get(t.Context(), "idle")
	require.Error(t, gone)
	_, kept := w.agent.ThreadReader.Get(t.Context(), "working")
	require.NoError(t, kept)
}
