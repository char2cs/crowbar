package random

import (
	"encoding/hex"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"
)

const shortBytes = 4

type importedNames struct {
	imports Imports
}

func New(imports Imports) Names {
	return &importedNames{imports: imports}
}

func (n *importedNames) Short() string {
	return hex.EncodeToString(handover.Values(n.imports.Release, n.imports.Bytes(shortBytes)))
}
