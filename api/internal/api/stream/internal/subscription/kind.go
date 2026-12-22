package subscription

import "slices"

type Kind string

const (
	Space      Kind = "space"
	Spaces     Kind = "spaces"
	Chat       Kind = "chat"
	Operations Kind = "operations"
	Files      Kind = "files"
	Lsp        Kind = "lsp"
	Doc        Kind = "doc"
)

func (k Kind) keyed() (keyed bool) {
	return slices.Contains([]Kind{Space, Chat, Files, Lsp, Doc}, k)
}

func (k Kind) unkeyed() (unkeyed bool) {
	return slices.Contains([]Kind{Spaces, Operations}, k)
}
