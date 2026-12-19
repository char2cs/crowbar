package schedule

import "github.com/char2cs/crowbar/api/internal/domain"

type Tick struct {
	Extension domain.ExtensionID
	Event     string
	SpaceID   string
}
