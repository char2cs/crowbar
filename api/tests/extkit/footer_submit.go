package extkit

import "encoding/json"

const footersKey = "footers"

type footerSubmit struct {
	Ext    string          `json:"ext"`
	Submit string          `json:"submit"`
	Values json.RawMessage `json:"values,omitempty"`
}
