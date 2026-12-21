package bundle

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/version/role"
)

const GitID = extension.ID("git")

type Unpacker struct {
	Staging
	Intake
	Catalog  role.Catalog
	Rotation role.Rotation
	Removal  role.Removal
	Reader   role.Reader
}
