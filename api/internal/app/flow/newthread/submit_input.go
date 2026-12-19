package newthread

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type SubmitInput struct {
	Request  CreateRequest
	Owner    extension.ID
	OwnerKey string
	Declared []extension.ID
	Attempt  int
}
