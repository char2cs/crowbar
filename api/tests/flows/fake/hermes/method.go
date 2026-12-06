package hermesfake

import "encoding/json"

type method func(c *conn, params json.RawMessage) reply
