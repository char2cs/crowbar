package protocol

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/apidriver"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/apiframe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/apiwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/connectref"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient"
)

type Conn = apidriver.Conn

type ApidriverEvent = apiframe.Event

type ApidriverOrigin = apiwire.Origin

type ConnectExec = connectref.Exec

type Endpoint = connectref.Endpoint

type JSONRPCStdio = connectref.Stdio

var ErrApidriverSessionLost = apiclient.ErrSessionLost
