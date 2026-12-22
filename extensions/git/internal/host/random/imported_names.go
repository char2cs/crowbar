package random

import "encoding/hex"

const shortBytes = 4

type importedNames struct {
	imports Imports
}

func New(imports Imports) Names {
	return &importedNames{imports: imports}
}

func (n *importedNames) Short() string {
	return hex.EncodeToString(n.imports.Bytes(shortBytes).Slice())
}
