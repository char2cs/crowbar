package thread

import "github.com/char2cs/crowbar/api/internal/engine/agent"

type Attachments interface {
	Upload(
		req UploadRequest,
	) (
		stored agent.StoredAttachment,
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
