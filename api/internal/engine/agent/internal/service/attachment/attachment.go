package attachment

import (
	"io"

	stored "github.com/char2cs/crowbar/api/internal/engine/agent/internal/attachment"
)

type Attachment interface {
	Upload(
		threadID string,
		uploadID string,
		originalName string,
		data []byte,
	) (
		stored.StoredAttachment,
		error,
	)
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
		stored.StoredAttachment,
		error,
	)
	Abort(
		threadID string,
		uploadID string,
	) error
	Get(
		threadID string,
		fileName string,
	) (
		[]byte,
		string,
		error,
	)
}

func New(
	deps Deps,
) Attachment {
	return keeping{files: deps.Files}
}
