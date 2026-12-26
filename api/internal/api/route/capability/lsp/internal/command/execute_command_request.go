package command

import "encoding/json"

type executeCommandRequest struct {
	Path      string          `json:"path" binding:"required"`
	Command   string          `json:"command" binding:"required"`
	Arguments json.RawMessage `json:"arguments,omitempty"`
}
