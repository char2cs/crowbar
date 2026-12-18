package contract

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/operation"
)

type OperationsPorts struct {
	Starter  operation.OperationStarter
	Lease    operation.OperationLease
	Cancel   operation.OperationCancel
	Finisher operation.OperationFinisher
	Call     OperationsCall
}
