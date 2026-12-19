package registry_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type unreadableRecords struct {
	*backend
}

func (unreadableRecords) FindByKey(
	context.Context,
	extension.ID,
) (
	*registry.Record,
	error,
) {
	return nil, errRead
}

func TestStandingFailsWhenTheRecordCannotBeRead(t *testing.T) {
	reg := registry.New(unreadableRecords{backend: newBackend()}, newShelf(), newBackend())

	_, bootErr := registry.NewBootOwners(reg).Standing(context.Background(), gitID)
	_, callErr := registry.NewCallDirectory(reg).Standing(context.Background(), gitID)

	require.ErrorIs(t, bootErr, errRead)
	require.ErrorIs(t, callErr, errRead)
}
