package extension

import "github.com/char2cs/crowbar/api/internal/engine/extension/port"

type OperationPorts struct {
	Starter  port.OperationStarter
	Lease    port.OperationLease
	Cancel   port.OperationCancel
	Finisher port.OperationFinisher
}
