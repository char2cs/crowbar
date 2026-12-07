package decoration

import "github.com/char2cs/crowbar/api/internal/domain"

type Scope struct {
	Owner  domain.ExtensionID
	Space  string
	Target Target
}
