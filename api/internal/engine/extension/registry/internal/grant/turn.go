package grant

import "github.com/char2cs/crowbar/api/internal/domain"

type Turn struct {
	Extension domain.ExtensionID
	Decision  Decision
	Providers []string
}
