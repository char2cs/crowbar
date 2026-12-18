package policy

import (
	"fmt"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/layerrule/internal/place"
)

const deniedMessage = "imports %s: %s"

type rule func(from place.Place, to place.Place) string

func Violation(
	from place.Place,
	to place.Place,
) string {
	if from.Contains(to) {
		return ""
	}
	for _, each := range rules() {
		if reason := each(from, to); reason != "" {
			return fmt.Sprintf(deniedMessage, to.Path, reason)
		}
	}
	return ""
}

func rules() []rule {
	return []rule{
		appToAPIRule,
		apiEntryRule,
		ownRootRule,
		leafRule,
		onlyLayers(place.LayerDomain, domainReason, place.LayerDomain),
		onlyLayers(place.LayerCore, coreReason, place.LayerDomain, place.LayerCore),
		onlyLayers(place.LayerAdapter, adapterReason, place.LayerDomain, place.LayerCore),
		engineRule,
		agentStageRule,
		restrict(place.LayerRepository, repositoryReason, repositoryAllows),
		restrict(place.LayerFlow, flowReason, flowAllows),
		restrict(place.LayerUsecase, usecaseReason, usecaseAllows),
		restrict(place.LayerAccess, accessReason, accessAllows),
		apiRule,
	}
}
