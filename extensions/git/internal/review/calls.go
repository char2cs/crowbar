package review

type Calls interface {
	List(topic string) []string
	Complete(
		waitID string,
		value ToolResult,
	) error
}
