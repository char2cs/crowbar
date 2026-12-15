package random

import "encoding/hex"

const shortBytes = 4

type Names struct {
	imports Imports
}

func New(imports Imports) *Names {
	return &Names{imports: imports}
}

func (n *Names) Short() string {
	return hex.EncodeToString(n.imports.Bytes(shortBytes).Slice())
}
