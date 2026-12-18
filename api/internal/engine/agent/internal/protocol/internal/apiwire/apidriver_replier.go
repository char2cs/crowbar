package apiwire

import "encoding/json"

type ApidriverReplier interface {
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
