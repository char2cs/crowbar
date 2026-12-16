package newthread

import "github.com/char2cs/crowbar/api/internal/domain"

type SubmitInput struct {
	Request  CreateRequest
	Owner    domain.ExtensionID
	OwnerKey string
	Declared []domain.ExtensionID
	Attempt  int
}
