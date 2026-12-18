package fake

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Placed struct {
	Space     string
	Thread    domain.ThreadID
	Placement folder.Placement
}
