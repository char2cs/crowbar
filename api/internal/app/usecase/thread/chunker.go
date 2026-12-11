package thread

import (
	"io"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Chunker interface {
	Begin(
		threadID string,
		uploadID string,
		originalName string,
		size int64,
	) (
		int64,
		error,
	)
	Append(
		threadID string,
		uploadID string,
		offset int64,
		chunk io.Reader,
	) (
		int64,
		error,
	)
	Complete(
		threadID string,
		uploadID string,
		originalName string,
		size int64,
	) (
		agent.StoredAttachment,
		error,
	)
}
