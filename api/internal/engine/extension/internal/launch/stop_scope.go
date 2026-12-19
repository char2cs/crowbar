package launch

import "github.com/char2cs/crowbar/api/internal/domain"

type StopScope struct {
	Owner    domain.ExtensionID
	Template string
}
