package browser_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	accessbrowser "github.com/char2cs/crowbar/api/internal/app/access/browser"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/browser"
)

func TestNew_WithoutAttachedDesktopRefusesCalls(t *testing.T) {
	access := accessbrowser.New(workbench.New())

	_, err := access.Do(context.Background(), threadID, "open", "", nil)

	require.ErrorIs(t, err, workbench.ErrNoDesktop)
	require.JSONEq(t, `[]`, string(access.Tabs(threadID)))
}
