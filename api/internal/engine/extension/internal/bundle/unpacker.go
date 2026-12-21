package bundle

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/version/release"
)

const GitID = extension.ID("git")

type Unpacker struct {
	Staging
	Intake
	Catalog  release.Catalog
	Rotation release.Rotation
	Removal  release.Removal
	Reader   release.Reader
}
