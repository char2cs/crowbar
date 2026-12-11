package structure

import "github.com/char2cs/crowbar/api/internal/domain"

type SpaceOwner struct {
	ID      domain.ExtensionID
	Name    string
	Enabled bool
	Removes bool
}
