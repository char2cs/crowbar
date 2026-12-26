package call

import "encoding/json"

type Params struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}
