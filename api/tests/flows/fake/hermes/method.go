package hermesfake

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/rpc"
)

type method func(c *rpc.Conn, params json.RawMessage) rpc.Reply
