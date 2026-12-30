package locate

import "github.com/char2cs/crowbar/extensions/git/internal/forge/kind"

type Repository struct {
	Root string
	Slug string
	Kind kind.Kind
}
