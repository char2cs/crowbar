package submit_test

import (
	"context"
	"errors"
	"maps"
	"slices"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	portstore "github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/submit"
)

type memory[T any, K comparable] struct {
	mu    sync.Mutex
	items map[K]T
	key   func(T) K
}

func newMemory[T any, K comparable](
	key func(T) K,
) *memory[T, K] {
	return &memory[T, K]{items: map[K]T{}, key: key}
}

func (m *memory[T, K]) FindByKey(
	_ context.Context,
	id K,
) (
	*T,
	error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	item, found := m.items[id]
	if !found {
		return nil, nil
	}
	return &item, nil
}

func (m *memory[T, K]) FindAll(
	_ context.Context,
) (
	[]T,
	error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Collect(maps.Values(m.items)), nil
}

func (m *memory[T, K]) Save(
	_ context.Context,
	item T,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items[m.key(item)] = item
	return nil
}

func (m *memory[T, K]) Delete(
	_ context.Context,
	id K,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.items, id)
	return nil
}

func (m *memory[T, K]) Atomically(
	_ context.Context,
	fn func(tx portstore.Tx[T, K]) error,
) error {
	return fn(memoryTx[T, K]{m})
}

type memoryTx[T any, K comparable] struct {
	*memory[T, K]
}

func (memoryTx[T, K]) Native() any { return nil }

type emitter struct{}

func (emitter) Emit(
	_ context.Context,
	_ any,
	_ event.Fact,
) error {
	return nil
}

func ownerRegistry(
	t *testing.T,
	remove string,
) (
	reg registry.Registry,
) {
	t.Helper()
	return declaredRegistry(t, func(given *registry.Offer) {
		given.Entry.Contributions.Folders.Owner = true
		given.Entry.Contributions.Folders.Remove = remove
		if remove != "" {
			given.Entry.Contributions.Handlers = []string{remove}
		}
	})
}

func plainRegistry(
	t *testing.T,
) (
	reg registry.Registry,
) {
	t.Helper()
	return declaredRegistry(t, func(*registry.Offer) {})
}

func declaredRegistry(
	t *testing.T,
	edit func(given *registry.Offer),
) (
	reg registry.Registry,
) {
	t.Helper()
	reg = registry.New(
		newMemory(func(item registry.Record) extension.ID { return item.ID }),
		newMemory(func(item registry.Book) extension.ID { return item.Extension }),
		emitter{},
	)
	given := registry.Offer{ID: "demo"}
	given.Entry.Name = "Demo"
	edit(&given)
	require.NoError(t, reg.Installing.Install(t.Context(), registry.Candidate{ID: "demo", Release: registry.Release{Version: "1.0.0", Digest: "d"}}))
	require.NoError(t, reg.Installing.Declare(given))
	require.NoError(t, reg.Powering.Enable(t.Context(), "demo"))
	return reg
}

var _ structure.SpaceExtensions = submit.NewSpaceOwners(nil, nil, nil)

type ownersCase struct {
	name   string
	remove string
	owns   bool
	want   []owned.Owner
}

func TestSpaceOwnersOwners(t *testing.T) {
	tests := []ownersCase{
		{"an owner that declares a remove", "demo.remove", true, []owned.Owner{{ID: "demo", Name: "Demo", Enabled: true, Removes: true}}},
		{"an owner that declares none", "", true, []owned.Owner{{ID: "demo", Name: "Demo", Enabled: true}}},
		{"an extension that owns no folder", "", false, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c ownersCase) check(t *testing.T) {
	held := plainRegistry(t)
	if c.owns {
		held = ownerRegistry(t, c.remove)
	}

	assert.Equal(t, c.want, submit.NewSpaceOwners(newHost(), newHost(), held.Declared).Owners())
}

type removeCase struct {
	name    string
	remove  string
	failure error
	wantErr bool
	missing bool
}

func TestSpaceOwnersRemove(t *testing.T) {
	tests := []removeCase{
		{name: "an owner that declares a remove", remove: "demo.remove"},
		{name: "an extension that declares none", missing: true, wantErr: true},
		{name: "a failing remove action", remove: "demo.remove", failure: errors.New("guest failed"), wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c removeCase) check(t *testing.T) {
	removal := owned.Removal{
		Owner:   "demo",
		Folder:  folder.Folder{ID: "folder-1", Space: "space-1", OwnerKey: "repo"},
		Origin:  origin.User(),
		Key:     "key/folder-1",
		Consent: consent.DiscardWorkAtRisk,
	}
	host := newHost()
	host.actionFail = c.failure

	err := submit.NewSpaceOwners(host, host, ownerRegistry(t, c.remove).Declared).Remove(t.Context(), removal)

	if c.missing {
		require.ErrorIs(t, err, fault.ErrNotFound)
		assert.Empty(t, host.actions)
		return
	}
	if c.wantErr {
		require.ErrorIs(t, err, c.failure)
		return
	}
	require.NoError(t, err)
	require.Len(t, host.actions, 1)
	ran := host.actions[0]
	assert.Equal(t, "demo.remove", ran.action)
	assert.Equal(t, "/spaces/one", ran.call.SpaceRoot)
	assert.EqualValues(t, "repo", ran.call.FolderKey)
	assert.EqualValues(t, "key/folder-1", ran.call.IdempotencyKey)
	assert.Equal(t, consent.DiscardWorkAtRisk, *ran.call.Consent)
	assert.Equal(t, "{}", ran.values)
}

type actCase struct {
	name       string
	values     string
	wantValues string
	failure    error
}

func TestSpaceOwnersAct(t *testing.T) {
	tests := []actCase{
		{name: "the stored call with its values", values: `{"a":1}`, wantValues: `{"a":1}`},
		{name: "no values default to an empty object", wantValues: "{}"},
		{name: "a failing action", failure: errors.New("guest failed")},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c actCase) check(t *testing.T) {
	host := newHost()
	host.actionFail = c.failure

	err := submit.NewSpaceOwners(host, host, ownerRegistry(t, "demo.remove").Declared).Act(t.Context(), owned.Action{
		Owner:     "demo",
		Folder:    folder.Folder{ID: "folder-1", Space: "space-1", OwnerKey: "repo"},
		Action:    "demo.discard",
		Values:    c.values,
		Origin:    origin.User(),
		Key:       "key/folder-1",
		Consent:   consent.DiscardWorkAtRisk,
		Operation: "op-1",
		State:     []byte(`{"checked":true}`),
	})

	if c.failure != nil {
		require.ErrorIs(t, err, c.failure)
		return
	}
	require.NoError(t, err)
	require.Len(t, host.actions, 1)
	ran := host.actions[0]
	assert.Equal(t, "demo.discard", ran.action)
	assert.Equal(t, c.wantValues, ran.values)
	assert.EqualValues(t, "repo", ran.call.FolderKey)
	assert.EqualValues(t, "key/folder-1", ran.call.IdempotencyKey)
	assert.JSONEq(t, `{"checked":true}`, string(ran.call.RetryState))
	assert.Equal(t, "op-1", ran.call.Operation)
}

func TestSpaceOwnersAct_RefusesAnUnreadableSpace(t *testing.T) {
	host := newHost()
	host.scopeFail = errors.New("no space")

	err := submit.NewSpaceOwners(host, host, ownerRegistry(t, "demo.remove").Declared).Act(t.Context(), owned.Action{Owner: "demo"})

	require.Error(t, err)
	assert.Empty(t, host.actions)
}
