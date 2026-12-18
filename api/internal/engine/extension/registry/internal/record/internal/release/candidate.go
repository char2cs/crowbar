package release

import "github.com/char2cs/crowbar/api/internal/domain"

type Candidate struct {
	ID      domain.ExtensionID
	Release Release
	Compat  Compat
	Storage int
}
