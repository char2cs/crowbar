package newthread

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type PlaceInput struct {
	Space    string
	Thread   string
	Owner    extension.ID
	Returned string
}
