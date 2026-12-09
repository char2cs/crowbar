package fake

import "time"

type pendingWait struct {
	topic     string
	deadline  time.Time
	onTimeout ToolResult
}
