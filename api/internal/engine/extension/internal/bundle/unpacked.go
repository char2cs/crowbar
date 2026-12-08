package bundle

import "github.com/char2cs/crowbar/api/internal/domain"

type Unpacked struct {
	ID      domain.ExtensionID
	Version string
	Digest  string
}
