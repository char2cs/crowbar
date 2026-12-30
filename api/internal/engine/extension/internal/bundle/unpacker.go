package bundle

import "github.com/char2cs/crowbar/api/internal/engine/extension/internal/version/release"

type Unpacker struct {
	Staging
	Intake
	Catalog  release.Catalog
	Rotation release.Rotation
	Removal  release.Removal
	Reader   release.Reader
}
