package thread

import (
	"io"

	"github.com/char2cs/crowbar/api/internal/app/model"
)

type Uploads interface {
	Begin(
		id string,
		uploadID string,
		fileName string,
		size int64,
	) (
		offset int64,
		err error,
	)
	Append(
		id string,
		uploadID string,
		offset int64,
		chunk io.Reader,
	) (
		next int64,
		err error,
	)
	Complete(
		id string,
		uploadID string,
		fileName string,
		size int64,
	) (
		stored model.ThreadAttachmentView,
		err error,
	)
}
