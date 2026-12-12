package domain

import "encoding/json"

type CatalogueEventView struct {
	Name   string          `json:"name"`
	Schema json.RawMessage `json:"schema"`
}
