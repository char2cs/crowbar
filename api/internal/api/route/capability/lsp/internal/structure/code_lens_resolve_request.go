package structure

import "encoding/json"

type codeLensResolveRequest struct {
	Path string          `json:"path" binding:"required"`
	Lens json.RawMessage `json:"lens" binding:"required"`
}
