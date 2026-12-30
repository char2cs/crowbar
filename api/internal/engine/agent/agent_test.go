package agent_test

import (
	"cmp"
	"context"
	"database/sql"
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
	"unicode/utf8"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/due"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/edit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/engagement"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/run"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"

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
	domainagent "github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/revive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/step"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
	modelterminal "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	threadservice "github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/deadletter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
	"github.com/char2cs/crowbar/api/internal/testutil/memory"
	"github.com/char2cs/crowbar/api/internal/testutil/peer"
)

const (
	spaceID   = "s1"
	rootDir   = "/space"
	folderKey = "f1"
	targetKey = "f2"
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

func (p *fakePlacement) Put(
	ctx context.Context,
	space string,
	id thread.ID,
	at folder.Placement,
) error {
	return p.Place(ctx, space, id, at)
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
	forgotten []string
	mu        sync.Mutex
	states    map[string]modelledger.State
	rows      map[string][]modelledger.Row
	seq       int64

	subscribers []func(string, []modelledger.Row, modelledger.State)
	beforeState func()
	released    []string
}

func (l *fakeLedger) Summary(
	ctx context.Context,
	chatID string,
) (
	modelledger.Summary,
	error,
) {
	held, err := l.State(ctx, chatID)
	return held.Summary(), err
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
	hook := l.beforeState
	l.beforeState = nil
	l.mu.Unlock()
	if hook != nil {
		hook()
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.states[id].Clone(), nil
}

func (l *fakeLedger) beforeNextState(
	hook func(),
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.beforeState = hook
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
	folderDir   string
	targetDir   string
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
	built       *graph.Built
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
	w, ports := newPorts(t, bin)
	var err error
	w.agent, err = agent.New(t.Context(), ports)
	require.NoError(t, err)
	t.Cleanup(func() { _ = w.agent.Lifecycle.Shutdown(context.WithoutCancel(t.Context())) })
	return w
}

func newPorts(
	t *testing.T,
	bin env.BinPath,
) (
	w world,
	ports agent.Ports,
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
	folderDir, targetDir := t.TempDir(), t.TempDir()
	w = world{
		folderDir:   folderDir,
		targetDir:   targetDir,
		db:          db,
		home:        home,
		blobs:       &fakeBlobs{},
		preferences: &fakePreferences{},
		placement:   &fakePlacement{paths: map[string]string{folderKey: folderDir, targetKey: targetDir}},
		ledger:      &fakeLedger{states: map[string]modelledger.State{}, rows: map[string][]modelledger.Row{}},
		terminal:    &fakeTerminal{watching: make(chan struct{}, 1), stopped: make(chan string, 1)},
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
	return w, agent.Ports{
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
		LedgerSummaries:     w.ledger,
		LedgerRefs:          fakeToolOutput{},
		BlobCollector:       fakeToolOutput{},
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
		TerminalScreen:      w.terminal,
		Paths:               fakePaths{},
		BinPath:             bin,
		HookURL:             fakeHookURL{},
		Servers:             fakeServers{},
		Blobs:               w.blobs,
		BlobNaming:          fakeBlobNaming{},
		PromptTexts:         fakeTexts{},
		HandoffTexts:        fakeTexts{},
		ChatTelemetry:       w.telemetry,
		ClaimCancellations:  memory.NewStore(func(c domainagent.ClaimCancellation) string { return c.Thread }),
		DaemonHost:          "127.0.0.1:7777",
		CrowbarBin:          "crowbar",
		AnswerAfter:         time.After,
		HTTP:                http.DefaultClient,
		ProviderPreferences: w.preferences,
		ManifestFetch:       &memoryManifest{},
		PermissionDefaults:  w.defaults,
		Now:                 createdAt,
	}
}

func newAssembledWorld(
	t *testing.T,
) world {
	t.Helper()
	w, ports := newPorts(t, fakeBin{})
	parked := due.NewParkedReports(ports.ParkedOperations)
	records, err := store.New(t.Context(), ports.DB, ports.Events, ports.Snapshots, ports.Emitter, parked.Parked, ports.ThreadFolders)
	require.NoError(t, err)
	built, err := graph.Build(t.Context(), ports, records)
	require.NoError(t, err)
	records.Subscribe(built.Snapshot.Changes.Changed)
	t.Cleanup(func() {
		built.Live.Table.ExitAll(model.AgentExitDaemonRestart)
		built.Live.Background.Stop()
		built.Live.Conns.CloseAll()
		built.Discovery.Live.Close()
		_ = records.Shutdown(context.WithoutCancel(t.Context()))
	})
	w.built = built
	w.agent = assembled(ports, built)
	return w
}

func assembled(
	ports agent.Ports,
	built *graph.Built,
) *agent.Agent {
	return &agent.Agent{
		ThreadReader: threadservice.New(threadservice.Deps{
			Thread: built.Thread, Records: built.Records, Running: built.Live.Running, Offset: ports.ThreadOffset,
		}),
		Engagement: engagement.New(built.Thread, built.Transcript.Turns, ports.Ledger, built.Seals, built.Records, built.Quiet),
		ThreadEditor: edit.New(edit.Deps{
			Thread: built.Thread, Stop: built.Stop.Thread, Selection: built.Prompt.Prompt,
			Native: built.Native, Table: built.Live.Table, Attached: built.Live.Attached,
		}),
		Runs: run.New(run.Deps{
			Prompt: built.Prompt.Prompt, Answer: built.Prompt.Answer, WaitAnswer: built.Prompt.TermwaitAnswer,
			Stop: built.Stop.Thread, Kill: built.Stop.Kill, ShellStop: built.Compact.Shellstop,
			Resume: built.Switching.Resume, Switching: built.Switching.Provider, Compact: built.Compact.Compact,
			Unviewed: built.Unviewed, Ingest: built.Ingest.Committing,
		}),
	}
}

func (w world) create(
	t *testing.T,
	id string,
) agent.Thread {
	t.Helper()
	found, err := w.agent.ThreadEditor.Create(t.Context(), agent.ThreadSpec{
		ID: id, SpaceID: spaceID, Folder: folderKey, Prompt: "hello", ProviderID: claude, Surface: agent.SurfaceChat,
	})
	require.NoError(t, err)
	return found
}

func TestNew_BuildsTheThreadsRoleOverItsPorts(t *testing.T) {
	w := newWorld(t)

	found := w.create(t, "t1")

	assert.Equal(t, w.folderDir, found.Cwd)
	assert.Equal(t, setting.PermissionLevels()[2], found.PermissionLevel)
}

func TestNew_WiresEachRoleToItsOwnCollaborator(t *testing.T) {
	roles := []struct {
		name   string
		effect func(t *testing.T, w world)
	}{
		{name: "runners count the refused hooks of the dead letter store", effect: countsRefusedHooks},
		{name: "providers store the default permission level", effect: storesTheDefaultLevel},
		{name: "attachments keep an upload under the engine's home", effect: keepsAnUploadUnderHome},
		{name: "the chat reader lists the threads of the records", effect: listsTheRecordedThreads},
	}
	for _, role := range roles {
		t.Run(role.name, func(t *testing.T) {
			role.effect(t, newWorld(t))
		})
	}
}

func countsRefusedHooks(
	t *testing.T,
	w world,
) {
	t.Helper()
	require.NoError(t, w.letters.DeadLetter(t.Context(), deadletter.Letter{Reason: "unknown_runner"}))

	count, err := w.agent.Runners.DeadLetterCount(t.Context())

	require.NoError(t, err)
	assert.Equal(t, 1, count)
}

func storesTheDefaultLevel(
	t *testing.T,
	w world,
) {
	t.Helper()
	level := setting.PermissionLevels()[0]

	err := w.agent.Providers.SetDefaultPermissionLevel(t.Context(), level)

	require.NoError(t, err)
	assert.Equal(t, level, w.defaults.rows[setting.PermissionDefaultLevelKey].Level)
}

func keepsAnUploadUnderHome(
	t *testing.T,
	w world,
) {
	t.Helper()
	stored, err := w.agent.Attachments.Upload("t1", "u1", "note.txt", []byte("kept"))

	require.NoError(t, err)
	assert.Equal(t, []string{"kept"}, contentsNamed(t, w.home, filepath.Base(stored.Ref)))
}

func listsTheRecordedThreads(
	t *testing.T,
	w world,
) {
	t.Helper()
	w.create(t, "t1")

	found, err := w.agent.ChatReader.List(t.Context(), spaceID)

	require.NoError(t, err)
	require.Len(t, found, 1)
	assert.Equal(t, "t1", found[0].ID)
}

func contentsNamed(
	t *testing.T,
	root string,
	name string,
) (
	contents []string,
) {
	t.Helper()
	require.NoError(t, fs.WalkDir(os.DirFS(root), ".", func(
		file string,
		entry fs.DirEntry,
		err error,
	) error {
		if err != nil {
			return err
		}
		wanted := !entry.IsDir() && entry.Name() == name
		if !wanted {
			return nil
		}
		data, err := os.ReadFile(filepath.Join(root, file))
		contents = append(contents, string(data))
		return err
	}))
	return contents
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

var errNotOwned = errors.New("fake: the extension owns no such folder")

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

const (
	pasteOpen  = "\x1b[200~"
	pasteClose = "\x1b[201~"
	enterKey   = "\r"
)

type fakeInputLine struct {
	unread    string
	shown     string
	dialog    string
	afterRead string
	popup     map[string]string
	footer    string
	taken     []string
	answered  int
}

func (l *fakeInputLine) read() {
	chunk := l.unread
	l.unread = ""
	l.paste(chunk)
	if !strings.HasSuffix(chunk, enterKey) {
		l.dialog = cmp.Or(l.afterRead, l.dialog)
		return
	}
	if l.dialog != "" {
		l.answered++
		return
	}
	l.enter()
}

func (l *fakeInputLine) paste(
	chunk string,
) {
	for rest := chunk; l.dialog == ""; {
		_, opened, found := strings.Cut(rest, pasteOpen)
		if !found {
			return
		}
		body, after, _ := strings.Cut(opened, pasteClose)
		l.shown += strings.ReplaceAll(body, "\t", "    ")
		rest = after
	}
}

func (l *fakeInputLine) enter() {
	if continued, found := strings.CutSuffix(l.shown, "\\"); found {
		l.shown = continued + "\n"
		return
	}
	text := cmp.Or(l.popup[l.shown], strings.TrimSpace(l.shown))
	if command, shell := strings.CutPrefix(l.shown, "!"); shell {
		text = "shell: " + command
	}
	l.shown = ""
	l.taken = append(l.taken, text)
}

func (l *fakeInputLine) state() modelterminal.ScreenState {
	if l.dialog != "" {
		return modelterminal.ScreenState{Text: l.dialog, BracketedPaste: true}
	}
	rows := strings.Split("❯\u00a0"+strings.ReplaceAll(l.shown, "\n", "\n  "), "\n")
	return modelterminal.ScreenState{
		Text: strings.Join(rows, "\n") + "\n----\n  " + l.footer, CursorRow: len(rows) - 1, CursorCol: utf8.RuneCountInString(rows[len(rows)-1]),
		BracketedPaste: true,
	}
}

type fakeTerminal struct {
	mu       sync.Mutex
	created  [][]string
	ended    []string
	lines    map[string]*fakeInputLine
	moved    chan struct{}
	watching chan struct{}
	stopped  chan string
	written  map[string][]byte
	exits    map[string]func(code int, screen string)
	sessions int
	refusal  string
	broken   error
}

func (t *fakeTerminal) CreateCommand(
	_ context.Context,
	_ domainterminal.Owner,
	_ string,
	argv []string,
	_ []string,
	onExit func(code int, screen string),
) (
	string,
	error,
) {
	t.mu.Lock()
	if broken := t.broken; broken != nil {
		t.mu.Unlock()
		return "", broken
	}
	t.sessions++
	id := fmt.Sprintf("session-%d", t.sessions)
	t.created = append(t.created, argv)
	if t.exits == nil {
		t.exits = map[string]func(code int, screen string){}
	}
	t.exits[id] = onExit
	refusal := t.refusal
	t.mu.Unlock()
	if refusal != "" {
		onExit(1, refusal)
	}
	return id, nil
}

func (t *fakeTerminal) TerminateGraceful(
	_ context.Context,
	sessionID string,
) error {
	t.mu.Lock()
	exit := t.exits[sessionID]
	ending := sessionID + ": " + t.lineLocked(sessionID).footer
	t.ended = append(t.ended, ending)
	t.mu.Unlock()
	told(t.stopped, ending)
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
	t.lineLocked(sessionID).unread += string(data)
	return nil
}

func (t *fakeTerminal) lineLocked(
	sessionID string,
) *fakeInputLine {
	if t.lines == nil {
		t.lines = map[string]*fakeInputLine{}
	}
	if t.lines[sessionID] == nil {
		t.lines[sessionID] = &fakeInputLine{}
	}
	return t.lines[sessionID]
}

func (t *fakeTerminal) watch(
	ctx context.Context,
	moved <-chan struct{},
) error {
	told(t.watching, struct{}{})
	select {
	case <-moved:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func told[T any](
	signal chan T,
	value T,
) {
	select {
	case signal <- value:
	default:
	}
}

func (t *fakeTerminal) endedSessions() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return slices.Clone(t.ended)
}

func (t *fakeTerminal) showFooter(
	footer string,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lineLocked(midTurnSession).footer = footer
	if t.moved != nil {
		close(t.moved)
		t.moved = nil
	}
}

func (t *fakeTerminal) firstLine() *fakeInputLine {
	t.mu.Lock()
	defer t.mu.Unlock()
	line := t.lineLocked(midTurnSession)
	if line.unread != "" {
		line.read()
	}
	return line
}

func (t *fakeTerminal) ScreenState(
	sessionID string,
) (
	modelterminal.ScreenState,
	error,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.lineLocked(sessionID).state(), nil
}

func (t *fakeTerminal) AwaitScreen(
	ctx context.Context,
	sessionID string,
	ready func(modelterminal.ScreenState) bool,
) error {
	for {
		t.mu.Lock()
		line := t.lineLocked(sessionID)
		state, unread := line.state(), line.unread != ""
		if unread {
			line.read()
		}
		if t.moved == nil {
			t.moved = make(chan struct{})
		}
		moved := t.moved
		t.mu.Unlock()
		if ready(state) {
			return nil
		}
		if unread {
			continue
		}
		if err := t.watch(ctx, moved); err != nil {
			return err
		}
	}
}

func (*fakeTerminal) Screen(
	string,
	uint64,
) (
	string,
	uint64,
	bool,
) {
	return "", 0, false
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

func (s fakeLedgerSweep) Forget(
	_ context.Context,
	id string,
) error {
	s.ledger.mu.Lock()
	defer s.ledger.mu.Unlock()
	s.ledger.forgotten = append(s.ledger.forgotten, id)
	return nil
}

func (s fakeLedgerSweep) Release(
	id string,
) {
	s.ledger.mu.Lock()
	defer s.ledger.mu.Unlock()
	s.ledger.released = append(s.ledger.released, id)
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

type fakeToolOutput struct{}

func (fakeToolOutput) BlobRefs(
	context.Context,
	string,
) (
	[]string,
	error,
) {
	return nil, nil
}

func (fakeToolOutput) RefsInUse(
	context.Context,
	[]string,
) (
	map[string]bool,
	error,
) {
	return nil, nil
}

func (fakeToolOutput) Collect(
	context.Context,
	...string,
) error {
	return nil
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

func (f *fakeThreadFolders) OwnerOf(
	context.Context,
	thread.ID,
) (
	extension.ID,
	error,
) {
	return "", nil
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
			launched, found := w.built.Live.Table.ByThread("t1")
			require.True(t, found)
			assert.Equal(t, tt.want, launched.LaunchPermissionLevel)
			require.NoError(t, w.agent.Runs.Stop(t.Context(), "t1"))
		})
	}
}

func followingWorld(
	t *testing.T,
	explicit string,
) world {
	t.Helper()
	w := newAssembledWorld(t)
	stages := w.built
	require.NoError(t, stages.Provider.Defaults.Set(t.Context(), "guarded"))
	w.create(t, "t1")
	if explicit != "" {
		require.NoError(t, w.agent.ThreadEditor.SetPermissionLevel(t.Context(), "t1", explicit))
	}
	require.NoError(t, stages.Provider.Defaults.Set(t.Context(), "full-auto"))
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
	stages := w.built
	d, err := stages.Descriptors.Get(t.Context(), codex, nil)
	require.NoError(t, err)
	in, out, linePeer := peer.StdioPipe(t)
	go serveHandshake(linePeer)
	driver, err := protocol.StartAPIDriver(t.Context(), d, protocol.JSONRPCStdio{In: in, Out: out}, nil)
	require.NoError(t, err)
	conn := link.NewConn[protocol.Conn, *spawn.AliasDescriptor](driver, func() {}, func() {})
	conn.Agent, conn.Template = d, template.Values{Cwd: w.folderDir, ChatID: threadID, Tmp: t.TempDir()}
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

func TestSpawnLifecycle_SpawningForAThreadThatDoesNotExistFails(t *testing.T) {
	w := newAssembledWorld(t)

	_, err := w.built.Lifecycle.Runner.Spawn(t.Context(), "gone", claude, step.Input{})

	require.Error(t, err)
	assert.Empty(t, w.terminal.created)
}

func TestPromptStages_PromptSentRightAfterConstructionReachesTheTerminal(t *testing.T) {
	w := newAssembledWorld(t)
	w.create(t, "t1")
	stages := w.built
	require.NoError(t, stages.Live.Table.Add(model.Runner{
		ID: "r1", ProviderID: claude, TerminalSession: "s1", CurrentChatID: "t1",
		LaunchPermissionLevel: setting.PermissionLevels()[2],
	}))

	_, err := stages.Prompt.Prompt.Send(t.Context(), "t1", "second", promptRequestID)

	require.NoError(t, err)
	assert.Contains(t, w.terminal.wrote("s1"), "second")
}

func TestPromptStages_WithoutALiveRunnerThePromptIsRefused(t *testing.T) {
	w := newAssembledWorld(t)
	w.create(t, "t1")

	_, err := w.built.Prompt.Prompt.Send(t.Context(), "t1", "second", promptRequestID)

	require.Error(t, err)
}

func TestReviveLauncher_ADormantThreadRevivesItsLastProvider(t *testing.T) {
	w := newAssembledWorld(t)
	w.create(t, "t1")
	found := modelrecord.Record{ID: "t1", ProviderID: claude}

	providerID, launch, err := w.built.Prompt.Revive.Target(t.Context(), found, "")

	require.NoError(t, err)
	assert.True(t, launch)
	assert.Equal(t, claude, providerID)
}

func TestReviveLauncher_ALiveThreadWithNoStagedProviderLaunchesNothing(t *testing.T) {
	w := newAssembledWorld(t)
	w.create(t, "t1")
	stages := w.built
	require.NoError(t, stages.Live.Table.Add(model.Runner{ID: "r1", ProviderID: claude, CurrentChatID: "t1"}))

	_, launch, err := stages.Prompt.Revive.Target(t.Context(), modelrecord.Record{ID: "t1", ProviderID: claude}, "")

	require.NoError(t, err)
	assert.False(t, launch)
}

func TestReviveLauncher_LaunchingADormantThreadSpawnsItsProviderWithTheChosenSelection(t *testing.T) {
	w := newAssembledWorld(t)
	w.create(t, "t1")
	stages := w.built
	found, err := stages.Records.Get(t.Context(), "t1")
	require.NoError(t, err)
	hold, ctx, err := stages.Live.Holds.Acquire(t.Context(), "t1")
	require.NoError(t, err)
	defer hold.Release()

	submission, err := stages.Prompt.Revive.Launch(ctx, hold, found, claude, revive.Request{
		RequestID: promptRequestID, Text: "carry on", Selection: &selection.Selection{Model: "sonnet", Effort: "high"},
	})

	require.NoError(t, err)
	assert.Equal(t, "session-1", submission.TerminalSessionID)
	require.Len(t, w.terminal.created, 1)
	argv := strings.Join(w.terminal.created[0], " ")
	assert.Contains(t, argv, "sonnet")
	assert.Contains(t, argv, "high")
}

func (w world) requestPreparedMove(
	t *testing.T,
	id string,
) {
	t.Helper()
	row, err := modelledger.NewRow(modelledger.KindMove, "", "", runner.Move{
		Phase: runner.MoveRequested, RequestID: requestID, To: targetKey, Prepare: "git.cut",
		PrepareValues: `{"a":1}`, Owner: "git",
	})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), id, row)
	require.NoError(t, err)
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
	failing    []thread.ID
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

func (f *fakeParkedOperations) Failing(
	context.Context,
	operation.Kind,
) (
	[]thread.ID,
	error,
) {
	return f.failing, nil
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
		Phase: runner.MoveRequested, RequestID: requestID, To: targetKey, ParentID: "parent", Order: &order, ToDir: w.targetDir,
	})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), "t1", row)
	require.NoError(t, err)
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

func (w world) liveTerminalRunner(
	t *testing.T,
	attached string,
) {
	t.Helper()
	live := w.built.Live
	require.NoError(t, live.Table.Add(model.Runner{
		ID: "r1", ProviderID: claude, CurrentChatID: "t1", TerminalSession: "term-runner",
	}))
	if attached == "" {
		return
	}
	live.Attached.Set("r1", binding.AttachedView[*spawn.AliasDescriptor]{TerminalSessionID: attached})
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

func TestEngagement_ASealedChatIsSentNothingUntilItIsUnsealed(t *testing.T) {
	w := newAssembledWorld(t)
	w.create(t, "t1")
	require.NoError(t, w.built.Live.Table.Add(model.Runner{
		ID: "r1", ProviderID: claude, TerminalSession: "s1", CurrentChatID: "t1",
		LaunchPermissionLevel: setting.PermissionLevels()[2],
	}))
	written, err := w.agent.Engagement.Seal(t.Context(), "t1")
	require.NoError(t, err)
	require.False(t, written)

	_, refused := w.agent.Runs.Send(t.Context(), "t1", "while sealed", uuid.NewString(), "", nil)
	w.agent.Engagement.Unseal("t1")
	_, sent := w.agent.Runs.Send(t.Context(), "t1", "afterwards", uuid.NewString(), "", nil)

	require.ErrorContains(t, refused, "This chat is being removed with its row.")
	require.NoError(t, sent)
	assert.NotContains(t, w.terminal.wrote("s1"), "while sealed")
	assert.Contains(t, w.terminal.wrote("s1"), "afterwards")
}
