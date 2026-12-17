//go:build integration

package tests

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/stream"
)

type feedConn struct {
	client *streamClient
	scope  string
	epoch  string
}

func dialFeed(t *testing.T, h *harness, chatID string, since int64) *feedConn {
	t.Helper()
	c := dialStream(t, h)
	ready := c.Next(t, isReady)
	fc := &feedConn{client: c, scope: "chat:" + chatID, epoch: ready.Epoch}
	c.Sub(t, fc.scope, since)
	return fc
}

func nextFeedFrame(t *testing.T, fc *feedConn) stream.Frame {
	t.Helper()
	return fc.client.Next(t, func(f stream.Frame) bool { return f.Scope == fc.scope })
}

func untilReady(t *testing.T, fc *feedConn) ([]int64, stream.Frame) {
	t.Helper()
	var seqs []int64
	for {
		f := nextFeedFrame(t, fc)
		if f.T == stream.FrameSynced {
			return seqs, f
		}
		require.Equal(t, stream.FrameRow, f.T, "only rows come before synced")
		seqs = append(seqs, f.Row.Seq)
	}
}
