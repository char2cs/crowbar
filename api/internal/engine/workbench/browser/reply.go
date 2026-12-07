package browser

import (
	"encoding/json"
	"fmt"
)

type reply struct {
	result json.RawMessage
	err    error
}

func responseReply(decoded frame) (
	r reply,
) {
	if decoded.OK {
		return reply{result: decoded.Result}
	}
	return reply{err: fmt.Errorf("browser: %s", decoded.Error)}
}
