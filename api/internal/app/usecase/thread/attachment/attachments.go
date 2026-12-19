package attachment

import (
	"github.com/char2cs/crowbar/api/internal/app/model"
)

type Attachments interface {
	Upload(
		req UploadRequest,
	) (
		stored model.ThreadAttachmentView,
		err error,
	)
	Get(
		id string,
		fileName string,
	) (
		data []byte,
		contentType string,
		err error,
	)
	Abort(
		id string,
		uploadID string,
	) error
}
