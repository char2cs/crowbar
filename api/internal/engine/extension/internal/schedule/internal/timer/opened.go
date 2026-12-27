package timer

import "github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule/internal/model"

type Opened interface {
	Open(subject model.Subject)
	Close(subject model.Subject)
}
