package protocol

import "encoding/json"

type apidriverReplier interface {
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
