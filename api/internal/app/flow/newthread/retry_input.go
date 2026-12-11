package newthread

import "github.com/char2cs/crowbar/api/internal/domain"

type RetryInput struct {
	Thread   string
	Owner    domain.ExtensionID
	Declared []domain.ExtensionID
}
