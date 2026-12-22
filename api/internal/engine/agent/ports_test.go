package agent_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

var errNotOwned = errors.New("fake: the extension owns no such folder")

type fakeScreen struct {
	state terminal.ScreenState
}

func (f fakeScreen) ScreenState(
	string,
) (
	terminal.ScreenState,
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
	rows map[string]agent.ProviderPreference
}

func (p *fakePreferences) FindByKey(
	_ context.Context,
	id string,
) (
	*agent.ProviderPreference,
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
	item agent.ProviderPreference,
) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.rows == nil {
		p.rows = map[string]agent.ProviderPreference{}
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
	rows []agent.ProviderPreference,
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
	row *agent.ModelManifestFetch
}

func (m *memoryManifest) FindByKey(
	context.Context,
	string,
) (
	*agent.ModelManifestFetch,
	error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.row, nil
}

func (m *memoryManifest) Save(
	_ context.Context,
	item agent.ModelManifestFetch,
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
	refusal  string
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
	letters []port.DeadLetter
}

func (d *fakeDeadLetters) DeadLetter(
	_ context.Context,
	letter port.DeadLetter,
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
