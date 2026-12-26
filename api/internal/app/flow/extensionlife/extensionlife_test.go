package extensionlife_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife"
	"github.com/char2cs/crowbar/api/internal/engine/extension/local"
)

var errBoom = errors.New("boom")

type brokenFiles struct{}

func (brokenFiles) Pending(
	context.Context,
) (
	[]local.Entry,
	error,
) {
	return nil, errBoom
}

func (brokenFiles) Folder() (
	dir string,
	err error,
) {
	return "", errBoom
}

func TestNew(t *testing.T) {
	flows := extensionlife.New(extensionlife.Deps{Files: brokenFiles{}})

	require.ErrorIs(t, flows.Cancel.Cancel(t.Context(), "flow"), errBoom)
	require.ErrorIs(t, flows.Drain.Drain(t.Context()), errBoom)
}
