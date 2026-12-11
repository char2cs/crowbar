package extension_test

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAccept_CallsWaitWhileTheUpdateIsBeingApplied(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	r.stageWidened(t, grownStorage)
	var refused error
	var once sync.Once
	r.guest.during = func() {
		once.Do(func() { refused = r.callTimes(t, 1) })
	}

	require.NoError(t, r.ext.Accept(context.Background(), demoID, decision()))

	require.ErrorContains(t, refused, "updating")
}
