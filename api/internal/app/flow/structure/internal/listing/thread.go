package listing

import (
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Thread struct {
	ID        string
	Placement domainfolder.Placement
}
