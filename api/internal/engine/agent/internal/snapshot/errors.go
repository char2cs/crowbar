package snapshot

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"

var (
	ErrThreadNotFound = transcript.ErrSnapshotThreadNotFound
	ErrBlobNotFound   = transcript.ErrSnapshotBlobNotFound
	ErrThreadDeleted  = transcript.ErrSnapshotThreadDeleted
)
