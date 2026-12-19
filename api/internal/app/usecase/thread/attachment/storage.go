package attachment

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Storage interface {
	Upload(
		threadID string,
		uploadID string,
		originalName string,
		data []byte,
	) (
		agent.StoredAttachment,
		error,
	)
	Get(
		threadID string,
		fileName string,
	) (
		[]byte,
		string,
		error,
	)
	Abort(
		threadID string,
		uploadID string,
	) error
}
