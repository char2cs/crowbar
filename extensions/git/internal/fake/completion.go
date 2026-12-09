package fake

type Completion struct {
	WaitID   string
	Result   ToolResult
	Failure  string
	TimedOut bool
}
