package thread_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/creator"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type footers bool

func (f footers) DeclaresFooter(
	context.Context,
	extension.ID,
) (
	bool,
	error,
) {
	return bool(f), nil
}

type roots string

func (r roots) Root(
	context.Context,
	string,
) (
	string,
	error,
) {
	return string(r), nil
}

type permissions struct{}

func (permissions) Default(
	context.Context,
) (
	string,
	error,
) {
	return "ask", nil
}

func (permissions) Levels(
	context.Context,
	string,
) (
	[]string,
	error,
) {
	return []string{"ask"}, nil
}

type providers struct{ err error }

func (p providers) RequireEnabled(
	context.Context,
	string,
) error {
	return p.err
}

type placement struct{}

func (placement) Standing(
	context.Context,
	domainthread.ID,
) (
	*folder.Placement,
	error,
) {
	return nil, nil
}

func (placement) Place(
	context.Context,
	string,
	domainthread.ID,
	folder.Placement,
) error {
	return nil
}

func (placement) Put(
	context.Context,
	string,
	domainthread.ID,
	folder.Drop,
) error {
	return nil
}

func (placement) Path(
	context.Context,
	string,
) (
	string,
	error,
) {
	return "", nil
}

func (placement) State(
	context.Context,
	string,
) (
	folder.State,
	error,
) {
	return folder.Ready(), nil
}

func (placement) Owner(
	context.Context,
	string,
) (
	string,
	error,
) {
	return "git", nil
}

type subtree struct{}

func (subtree) Subtree(
	_ context.Context,
	threadID string,
) (
	[]string,
	error,
) {
	return []string{threadID}, nil
}

type operations struct{}

func (operations) OpenCreates(
	context.Context,
) (
	[]string,
	error,
) {
	return []string{threadID}, nil
}

type emptyLedger struct{ ledgerport.Ledger }

func (emptyLedger) State(
	context.Context,
	string,
) (
	ledger.State,
	error,
) {
	return ledger.State{}, nil
}

func (emptyLedger) Do(
	_ context.Context,
	_ string,
	decide func(ledger.State) ([]row.Row, error),
) (
	rows []row.Row,
	_ ledger.State,
	err error,
) {
	rows, err = decide(ledger.State{})
	return rows, ledger.State{}, err
}

func newThreads(
	t *testing.T,
	declared footers,
	enabled error,
) *thread.Thread {
	t.Helper()
	return thread.New(thread.Deps{
		Records:     openStore(t),
		Running:     running{},
		Stopper:     idleStopper{},
		Parks:       exclusion.NewParks(),
		Dormancy:    idleStopper{},
		Placement:   placement{},
		Owners:      placement{},
		Footers:     declared,
		Roots:       roots("/space"),
		Permissions: permissions{},
		Providers:   providers{err: enabled},
		Subtree:     subtree{},
		Operations:  operations{},
		InChat:      unwatched,
		Ledger:      emptyLedger{},
		Now:         func() time.Time { return time.Unix(100, 0).UTC() },
	})
}

func spec() creator.Spec {
	return creator.Spec{ID: threadID, SpaceID: "s1", Prompt: "hello", ProviderID: "claude", Surface: model.SurfaceChat}
}

func TestDepsCreate_TakesTheCwdAndPermissionFromTheCollaborators(t *testing.T) {
	got, err := newThreads(t, false, nil).Create(t.Context(), spec())

	require.NoError(t, err)
	assert.Equal(t, "/space", got.Cwd)
	assert.Equal(t, "ask", got.PermissionLevel)
	assert.Equal(t, record.StatePending, got.State)
}

func TestDepsCreate_LeavesTheCwdEmptyWhenTheOwnerDeclaresAFooter(t *testing.T) {
	in := spec()
	in.Folder = "f1"

	got, err := newThreads(t, true, nil).Create(t.Context(), in)

	require.NoError(t, err)
	assert.Empty(t, got.Cwd)
}

func TestDepsCreate_RefusesAProviderThatIsNotEnabled(t *testing.T) {
	disabled := errors.New("provider disabled")

	_, err := newThreads(t, false, disabled).Create(t.Context(), spec())

	require.ErrorIs(t, err, disabled)
}

type idleStopper struct{}

func (idleStopper) AwaitDormant(
	context.Context,
	string,
) (
	model.Runner,
	bool,
	error,
) {
	return model.Runner{}, false, nil
}

func (idleStopper) Stop(
	context.Context,
	string,
) error {
	return nil
}

func unwatched(
	context.Context,
	string,
) {
}
