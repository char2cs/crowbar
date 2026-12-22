package importer_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/creation"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/importer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/creator"
)

type imports struct {
	specs []creation.ImportSpec
	mints []creator.Spec
	err   error
}

func (i *imports) Import(
	_ context.Context,
	spec creation.ImportSpec,
) (
	record.Record,
	error,
) {
	i.specs = append(i.specs, spec)
	return record.Record{}, i.err
}

func (i *imports) Mint(
	_ context.Context,
	spec creator.Spec,
) (
	record.Record,
	error,
) {
	i.mints = append(i.mints, spec)
	return record.Record{}, i.err
}

func TestNew_PutImportsThroughTheThread(t *testing.T) {
	recorded := &imports{}

	require.NoError(t, importer.New(importer.Deps{Thread: recorded}).Put(t.Context(), importer.ImportedThread{ID: "old"}))

	require.Len(t, recorded.specs, 1)
	require.Equal(t, "old", recorded.specs[0].ID)
}
