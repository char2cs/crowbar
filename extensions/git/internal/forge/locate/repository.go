package locate

import "github.com/char2cs/crowbar/extensions/git/internal/forge/kind"

type Repository struct {
	Root string
	Slug string
	Host string
	Name string
	Kind kind.Kind
}
