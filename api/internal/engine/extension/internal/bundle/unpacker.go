package bundle

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/version"
)

const GitID = extension.ID("git")

type Unpacker struct {
	Staging
	Intake
	Catalog  version.Catalog
	Rotation version.Rotation
	Removal  version.Removal
	Reader   version.Reader
}
