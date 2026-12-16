package domain

import "encoding/json"

type SubmitCall struct {
	Ext       ExtensionID
	Submit    string
	Values    json.RawMessage
	Space     string
	Folder    string
	OwnerKey  string
	Thread    ThreadID
	Key       IdempotencyKey
	Operation string
}
