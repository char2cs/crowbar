package model_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNew_CallWithoutADesktopIsAClearError(t *testing.T) {
	_, err := newBridge().Call(context.Background(), "chat1", "open", "", nil)
	require.ErrorIs(t, err, errNoDesktop)
}
