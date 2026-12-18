package extension

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/operation"
)

type OperationPorts struct {
	Starter  operation.Starter
	Lease    operation.Lease
	Cancel   operation.Canceller
	Finisher operation.Finisher
}
