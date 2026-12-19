package process

import (
	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"
)

func covers(
	scope brokermodel.StopScope,
	spec brokermodel.Spec,
) (
	covered bool,
) {
	ownerMatches := scope.Owner == "" || scope.Owner == spec.Owner
	templateMatches := scope.Template == "" || scope.Template == spec.Template
	return ownerMatches && templateMatches
}
