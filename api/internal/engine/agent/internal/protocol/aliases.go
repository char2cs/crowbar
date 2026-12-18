package protocol

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiframe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/connectref"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcconn"
)

type ApidriverEvent = apiframe.ApidriverEvent

type ApidriverOrigin = apiwire.ApidriverOrigin

type ConnectExec = connectref.ConnectExec

type Endpoint = connectref.Endpoint

type JSONRPCStdio = jsonrpcconn.JSONRPCStdio

var ErrApidriverSessionLost = apiclient.ErrApidriverSessionLost
