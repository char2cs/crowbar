package input

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Submission struct {
	Request  request.Request
	Owner    extension.ID
	OwnerKey string
	Declared []extension.ID
	Attempt  int
}
