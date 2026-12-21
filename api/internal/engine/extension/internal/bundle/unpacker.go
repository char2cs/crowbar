package bundle

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/version/store"
)

const GitID = extension.ID("git")

type Unpacker struct {
	Staging
	Intake
	Catalog  store.Catalog
	Rotation store.Rotation
	Removal  store.Removal
	Reader   store.Reader
}
