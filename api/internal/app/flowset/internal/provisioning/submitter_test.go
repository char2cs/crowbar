package provisioning_test

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/app/flowset/internal/provisioning"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type flowPorts struct {
	layout   tree.Tree
	spaces   []string
	started  []string
	finished []string
}

func newFlowPorts(
	t *testing.T,
) *flowPorts {
	t.Helper()
	held, err := domainfolder.New("folder-1", "space-1", domainfolder.UserOwner(), "")
	require.NoError(t, err)
	held.Style.Label = "Notes"
	layout, err := tree.Empty("space-1").InsertFolder(held, 0)
	require.NoError(t, err)
	return &flowPorts{layout: layout}
}

func (p *flowPorts) Tree(
	_ context.Context,
	space string,
) (
	folder.Snapshot,
	error,
) {
	p.spaces = append(p.spaces, space)
	return folder.Snapshot{Tree: p.layout}, nil
}

func (p *flowPorts) Folder(
	_ context.Context,
	space string,
	id string,
) (
	domainfolder.Folder,
	bool,
	error,
) {
	p.spaces = append(p.spaces, space)
	held, found := p.layout.Folder(id)
	return held, found, nil
}

func (p *flowPorts) PlacedFolder(
	_ context.Context,
	subject thread.ID,
) (
	string,
	bool,
	error,
) {
	at, placed := p.layout.Placement(subject)
	return at.Folder, placed, nil
}

func (p *flowPorts) DeclaresFooter(
	_ context.Context,
	_ extension.ID,
) (
	bool,
	error,
) {
	return false, nil
}

func (p *flowPorts) DeclaresSubmit(
	_ context.Context,
	_ extension.ID,
	_ string,
) (
	bool,
	error,
) {
	return false, nil
}

func (p *flowPorts) Footers(
	_ context.Context,
) (
	[]extension.ID,
	error,
) {
	return nil, nil
}

type flowEditor struct {
	ports *flowPorts
}

func (e flowEditor) Create(
	_ context.Context,
	spec agent.ThreadSpec,
) (
	agent.Thread,
	error,
) {
	return agent.Thread{ID: spec.ID}, nil
}

func (e flowEditor) Start(
	_ context.Context,
	id string,
) (
	agent.Thread,
	error,
) {
	e.ports.started = append(e.ports.started, id)
	return agent.Thread{ID: id}, nil
}

func (e flowEditor) Retry(
	_ context.Context,
	id string,
) (
	agent.Thread,
	error,
) {
	return agent.Thread{ID: id}, nil
}

func (e flowEditor) Fail(
	_ context.Context,
	id string,
	_ string,
) (
	agent.Thread,
	error,
) {
	return agent.Thread{ID: id}, nil
}

type flowSettler struct {
	ports *flowPorts
}

func (s flowSettler) Finish(
	_ context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	s.ports.finished = append(s.ports.finished, id)
	return domainoperation.Operation{ID: id}, nil
}

func (s flowSettler) Fail(
	_ context.Context,
	id string,
	_ error,
) (
	domainoperation.Operation,
	error,
) {
	return domainoperation.Operation{ID: id}, nil
}

func (s flowSettler) Reject(
	_ context.Context,
	id string,
	_ error,
) (
	domainoperation.Operation,
	error,
) {
	return domainoperation.Operation{ID: id}, nil
}

type flowProgress struct{}

func (flowProgress) Progress(
	_ context.Context,
	id string,
	_ domainoperation.Item,
) (
	domainoperation.Operation,
	error,
) {
	return domainoperation.Operation{ID: id}, nil
}

func TestProvisionAsync_SubmitReturnsBeforeTheFlowRuns(t *testing.T) {
	ports := newFlowPorts(t)
	background := provisioning.NewBackground(untracked)
	flow := newthread.New(newthread.Deps{
		Editor:   flowEditor{ports: ports},
		Settler:  flowSettler{ports: ports},
		Intents:  &reprovisionPorts{},
		Progress: flowProgress{},
		Folders:  ports,
		Footing:  ports,
	}).Provision
	req := newthread.CreateRequest{ID: "thread-1", Space: "space-1", Folder: "folder-1"}

	err := provisioning.NewProvision(flow, background).Submit(t.Context(), req)
	background.Wait(t.Context())

	require.NoError(t, err)
	assert.Equal(t, []string{"thread-1"}, ports.started)
	assert.Equal(t, []string{"thread-1"}, ports.finished)
	assert.Equal(t, []string{"space-1"}, slices.Compact(ports.spaces))
}
