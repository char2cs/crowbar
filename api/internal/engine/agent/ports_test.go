package agent_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type fakeWindow struct{}

func (fakeWindow) Window(
	context.Context,
	string,
	model.WindowSpec,
	[]string,
) (
	int64,
	error,
) {
	return 0, nil
}

type fakeOperations struct{}

func (fakeOperations) OpenCreates(
	context.Context,
) (
	[]string,
	error,
) {
	return nil, nil
}

type fakeScreen struct{}

func (fakeScreen) ScreenState(
	string,
) (
	model.ScreenState,
	error,
) {
	return model.ScreenState{}, nil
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

type fakeTools struct{}

func (fakeTools) MCPEnabled(
	context.Context,
	string,
) (
	bool,
	error,
) {
	return true, nil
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
	rows map[string]domain.AgentProviderPreference
}

func (p *fakePreferences) FindByKey(
	_ context.Context,
	id string,
) (
	*domain.AgentProviderPreference,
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
	item domain.AgentProviderPreference,
) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.rows == nil {
		p.rows = map[string]domain.AgentProviderPreference{}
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
	rows []domain.AgentProviderPreference,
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
	row *domain.AgentModelManifestFetch
}

func (m *memoryManifest) FindByKey(
	context.Context,
	string,
) (
	*domain.AgentModelManifestFetch,
	error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.row, nil
}

func (m *memoryManifest) Save(
	_ context.Context,
	item domain.AgentModelManifestFetch,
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
