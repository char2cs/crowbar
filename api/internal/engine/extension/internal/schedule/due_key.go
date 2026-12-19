package schedule

import "github.com/char2cs/crowbar/api/internal/domain"

type dueKey struct {
	extension domain.ExtensionID
	entry     string
	space     string
}
