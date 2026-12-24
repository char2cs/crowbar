package consent

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	KeepConsentName    = "keep-work-at-risk"
	DiscardConsentName = "discard-work-at-risk"
	WorkAtRiskReason   = "work-at-risk"
)

func ParseDeleteConsent(
	name string,
) (
	consent *DeleteConsent,
	err error,
) {
	switch name {
	case "":
		return nil, nil
	case KeepConsentName:
		held := KeepWorkAtRisk
		return &held, nil
	case DiscardConsentName:
		held := DiscardWorkAtRisk
		return &held, nil
	}
	return nil, problem.New(problem.InvalidArgument, fmt.Sprintf("consent %q must be %s or %s", name, KeepConsentName, DiscardConsentName))
}
