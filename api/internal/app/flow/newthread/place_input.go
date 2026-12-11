package newthread

import "github.com/char2cs/crowbar/api/internal/domain"

type PlaceInput struct {
	Space    string
	Thread   string
	Owner    domain.ExtensionID
	Returned string
}
