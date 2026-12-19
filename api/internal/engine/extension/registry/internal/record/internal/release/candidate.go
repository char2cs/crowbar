package release

import "github.com/char2cs/crowbar/api/internal/domain"

type Candidate struct {
	ID      domain.ExtensionID
	Release Artifact
	Compat  Compat
	Storage int
}
