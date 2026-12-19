package release

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Candidate struct {
	ID      extension.ID
	Release Artifact
	Compat  Compat
	Storage int
}
