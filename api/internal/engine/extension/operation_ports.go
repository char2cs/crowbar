package extension

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/operation"
)

type OperationPorts struct {
	Starter  operation.OperationStarter
	Lease    operation.OperationLease
	Cancel   operation.OperationCancel
	Finisher operation.OperationFinisher
}
