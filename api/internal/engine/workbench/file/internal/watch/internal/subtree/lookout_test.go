package subtree_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/subtree"
)

type ears struct {
	touched chan struct{}
	taken   chan struct{}
}

func (e ears) anchor(
	entries ...string,
) subtree.Anchor {
	return subtree.Anchor{
		Entries: entries,
		Touched: func() { offer(e.touched) },
		Taken:   func() { offer(e.taken) },
	}
}

func (e ears) wait() {
	select {
	case <-e.touched:
	case <-e.taken:
	}
}

func offer(
	signals chan<- struct{},
) {
	select {
	case signals <- struct{}{}:
	default:
	}
}

func lookoutOn(
	t *testing.T,
	entries ...string,
) (
	heard ears,
) {
	t.Helper()
	heard = ears{touched: make(chan struct{}, 1), taken: make(chan struct{}, 1)}
	lookout := subtree.NewLookout(heard.anchor(entries...))
	require.NoError(t, lookout.Start(t.Context()))
	t.Cleanup(lookout.Stop)
	return heard
}

func TestLookout_TellsWhenAnEntryAppears(t *testing.T) {
	entry := filepath.Join(t.TempDir(), "entry")
	heard := lookoutOn(t, entry)

	require.NoError(t, os.Mkdir(entry, 0o700))

	<-heard.touched
}

func TestLookout_Start(t *testing.T) {
	tests := []struct {
		name   string
		before func(lookout *subtree.Lookout)
		want   error
	}{
		{name: "after stop", before: (*subtree.Lookout).Stop, want: context.Canceled},
		{name: "after retire", before: (*subtree.Lookout).Retire, want: context.Canceled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lookout := subtree.NewLookout(subtree.Anchor{})
			tt.before(lookout)

			assert.ErrorIs(t, lookout.Start(t.Context()), tt.want)
		})
	}
}

func TestLookout_StopsWhileAChildStartedUnderItStillRuns(t *testing.T) {
	lookout := subtree.NewLookout(subtree.Anchor{Entries: []string{filepath.Join(t.TempDir(), "entry")}})
	require.NoError(t, lookout.Start(t.Context()))
	child := exec.CommandContext(t.Context(), "cat")
	stdin, err := child.StdinPipe()
	require.NoError(t, err)
	require.NoError(t, child.Start())

	lookout.Stop()

	require.NoError(t, stdin.Close())
	require.NoError(t, child.Wait())
}
