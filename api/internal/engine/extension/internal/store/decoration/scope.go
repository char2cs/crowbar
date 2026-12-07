package decoration

import "github.com/char2cs/crowbar/api/internal/domain"

type Scope struct {
	Owner  domain.ExtensionID
	Space  string
	Target Target
}

func (s Scope) Matches(
	key Key,
) bool {
	return (s.Owner == "" || s.Owner == key.Owner) &&
		(s.Space == "" || s.Space == key.Space) &&
		(s.Target.Kind == "" || s.Target.Kind == key.Target.Kind) &&
		(s.Target.ID == "" || s.Target.ID == key.Target.ID)
}
