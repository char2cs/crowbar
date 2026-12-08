package transcript

const (
	KindAnswer     = ""
	KindReasoning  = "reasoning"
	KindToolOutput = "tool_output"
	KindDiff       = "diff"
)

const (
	StreamAnswer     = "answer"
	toolOutputWindow = 64 << 10
	outputSeparator  = "\n\n"
)
