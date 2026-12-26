package browser_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/browser"
)

func TestNew_CallWithoutADesktopIsAClearError(t *testing.T) {
	_, err := browser.New().Do(context.Background(), "chat1", "open", "", nil)
	require.ErrorIs(t, err, browser.ErrNoDesktop)
}
