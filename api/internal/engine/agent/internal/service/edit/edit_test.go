package edit_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/edit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/creator"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

type edits struct {
	done []string
}

func (e *edits) log(
	step string,
) (
	record.Record,
	error,
) {
	e.done = append(e.done, step)
	return record.Record{}, nil
}

func (e *edits) Create(
	_ context.Context,
	spec creator.Spec,
) (
	record.Record,
	error,
) {
	return e.log("create " + spec.ID)
}

func (e *edits) Start(
	_ context.Context,
	id string,
) (
	record.Record,
	error,
) {
	return e.log("start " + id)
}

func (e *edits) Fail(
	_ context.Context,
	id string,
	_ string,
) (
	record.Record,
	error,
) {
	return e.log("fail " + id)
}

func (e *edits) Retry(
	_ context.Context,
	id string,
) (
	record.Record,
	error,
) {
	return e.log("retry " + id)
}

func (e *edits) Delete(
	_ context.Context,
	id string,
) (
	[]string,
	error,
) {
	e.done = append(e.done, "delete "+id)
	return []string{id}, nil
}

func (e *edits) DeleteUnless(
	_ context.Context,
	id string,
	_ func(context.Context, string) (bool, error),
) (
	bool,
	error,
) {
	e.done = append(e.done, "delete unless "+id)
	return true, nil
}

func (e *edits) Rename(
	_ context.Context,
	id string,
	_ string,
	_ string,
) error {
	e.done = append(e.done, "rename "+id)
	return nil
}

func (e *edits) SetSurface(
	_ context.Context,
	id string,
	surface string,
) error {
	e.done = append(e.done, "surface "+surface)
	return nil
}

func (e *edits) SetPermissionLevel(
	_ context.Context,
	_ string,
	level string,
) error {
	e.done = append(e.done, "level "+level)
	return nil
}

func (e *edits) SetSelection(
	_ context.Context,
	_ string,
	chosen string,
	_ string,
) error {
	e.done = append(e.done, "select "+chosen)
	return nil
}

func (e *edits) Stop(
	_ context.Context,
	id string,
) error {
	e.done = append(e.done, "stop "+id)
	return nil
}

func (e *edits) Show(
	_ context.Context,
	id string,
) error {
	e.done = append(e.done, "show "+id)
	return nil
}

func (e *edits) Hide(
	_ context.Context,
	id string,
) error {
	e.done = append(e.done, "hide "+id)
	return nil
}

func newWriter(
	recorded *edits,
	runners table.Table[runnerexit.Exit],
) edit.Writer {
	return edit.New(edit.Deps{
		Thread:    recorded,
		Stop:      recorded,
		Selection: recorded,
		Native:    recorded,
		Table:     runners,
		Attached:  binding.NewAttached[*spawn.AliasDescriptor](),
	})
}

func TestNew_EveryEditReachesItsOwner(t *testing.T) {
	recorded := &edits{}
	writer := newWriter(recorded, table.NewTable[runnerexit.Exit]())
	ctx := t.Context()

	_, createErr := writer.Create(ctx, creator.Spec{ID: "t1"})
	_, startErr := writer.Start(ctx, "t1")
	_, failErr := writer.Fail(ctx, "t1", "boom")
	_, retryErr := writer.Retry(ctx, "t1")
	require.NoError(t, writer.Stop(ctx, "t1"))
	_, deleteErr := writer.Delete(ctx, "t1")
	kept, unlessErr := writer.DeleteUnless(ctx, "t1", nil)
	require.NoError(t, writer.Rename(ctx, "t1", "title", "user"))
	require.NoError(t, writer.SetSelection(ctx, "t1", "opus", "high"))
	require.NoError(t, writer.SetPermissionLevel(ctx, "t1", "trusted"))

	require.NoError(t, createErr)
	require.NoError(t, startErr)
	require.NoError(t, failErr)
	require.NoError(t, retryErr)
	require.NoError(t, deleteErr)
	require.NoError(t, unlessErr)
	assert.True(t, kept)
	assert.Equal(t, []string{"create t1", "start t1", "fail t1", "retry t1", "stop t1", "delete t1", "delete unless t1", "rename t1", "select opus", "level trusted"}, recorded.done)
}
