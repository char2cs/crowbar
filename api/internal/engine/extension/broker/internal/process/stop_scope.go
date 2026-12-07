package process

import "github.com/char2cs/crowbar/api/internal/domain"

type StopScope struct {
	Owner    domain.ExtensionID
	Template string
}

func (s StopScope) covers(
	spec Spec,
) (
	covered bool,
) {
	ownerMatches := s.Owner == "" || s.Owner == spec.Owner
	templateMatches := s.Template == "" || s.Template == spec.Template
	return ownerMatches && templateMatches
}
