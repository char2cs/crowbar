package newthread

import "github.com/char2cs/crowbar/api/internal/domain"

type SubmitInput struct {
	Request  CreateRequest
	Owner    domain.ExtensionID
	Declared []domain.ExtensionID
	Attempt  int
}
