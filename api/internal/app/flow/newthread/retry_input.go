package newthread

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type RetryInput struct {
	Thread   string
	Owner    extension.ID
	Declared []extension.ID
}
