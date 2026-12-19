package descriptor

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

type APISpec = spec.APISpec

const (
	APIDeliveryStdio     = spec.APIDeliveryStdio
	APIDeliveryWebsocket = spec.APIDeliveryWebsocket
	APIDeliveryHTTP      = spec.APIDeliveryHTTP
	APIFormatNDJSON      = spec.APIFormatNDJSON
	APIFormatJSONRPCText = spec.APIFormatJSONRPCText
	APIFormatSSE         = spec.APIFormatSSE
)
