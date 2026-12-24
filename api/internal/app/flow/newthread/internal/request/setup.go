package request

import (
	"slices"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

const setupItemID = "newthread/setup"

func SetupItem(
	state domainoperation.State,
) domainoperation.Item {
	return domainoperation.Item{ID: setupItemID, Label: "Folder setup", State: state}
}

func SetupFailed(
	op domainoperation.Operation,
) bool {
	return slices.ContainsFunc(op.Items, func(item domainoperation.Item) bool {
		return item.ID == setupItemID && item.State == domainoperation.Failed
	})
}
