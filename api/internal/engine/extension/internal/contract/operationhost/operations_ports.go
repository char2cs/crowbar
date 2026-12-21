package operationhost

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/operation"
)

type OperationsPorts struct {
	Starter  operation.Starter
	Lease    operation.Lease
	Cancel   operation.Canceller
	Finisher operation.Finisher
	Call     OperationsCall
}
