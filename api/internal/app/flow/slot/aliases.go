package slot

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/courier"
	"github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/courier/port"
)

type (
	Courier = courier.Courier
	Caller  = port.Caller
)
