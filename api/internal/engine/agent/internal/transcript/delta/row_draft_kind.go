package delta

const (
	KindAnswer     = ""
	KindReasoning  = "reasoning"
	KindToolOutput = "tool_output"
	KindDiff       = "diff"
)

const (
	StreamAnswer     = "answer"
	ToolOutputWindow = 64 << 10
	OutputSeparator  = "\n\n"
)
