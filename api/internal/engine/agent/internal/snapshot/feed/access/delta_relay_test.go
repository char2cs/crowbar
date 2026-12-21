package access_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/snapshot"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feed/access"
)

type recordedDelta struct {
	threadID string
	delta    session.FeedDelta
}

type recordingPublishing struct {
	deltas []recordedDelta
}

func (r *recordingPublishing) Appended(
	string,
	[]ledger.Row,
) {
}

func (r *recordingPublishing) Delta(
	threadID string,
	delta session.FeedDelta,
) {
	r.deltas = append(r.deltas, recordedDelta{threadID: threadID, delta: delta})
}

func (r *recordingPublishing) Announce(
	snapshot.Announcement,
) {
}

func TestFramesRouteDeltasToTheFeed(t *testing.T) {
	feed := &recordingPublishing{}
	delta := session.FeedDelta{ID: "m1", Stream: "answer", N: 1, Text: "a"}

	access.NewFrames(feed).FeedDelta("t1", delta)

	assert.Equal(t, []recordedDelta{{threadID: "t1", delta: delta}}, feed.deltas)
}
