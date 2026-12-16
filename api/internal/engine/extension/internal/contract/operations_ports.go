package contract

import "github.com/char2cs/crowbar/api/internal/engine/extension/port"

type OperationsPorts struct {
	Starter  port.OperationStarter
	Lease    port.OperationLease
	Cancel   port.OperationCancel
	Finisher port.OperationFinisher
	Call     OperationsCall
}
