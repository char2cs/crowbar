package attachment

import (
	"github.com/char2cs/crowbar/api/internal/app/model/promptview"
)

type Attachment interface {
	Upload(
		req UploadRequest,
	) (
		stored promptview.AttachmentView,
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
