package containment

import "github.com/char2cs/crowbar/api/internal/domain/extension"

type asked struct {
	id   extension.ID
	kind crashCall
	job  string
}
