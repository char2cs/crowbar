package apiwire

import "encoding/json"

type Replier interface {
	Reply(
		id json.RawMessage,
		result json.RawMessage,
	) error
	ReplyError(
		id json.RawMessage,
		code int,
		message string,
	) error
}
