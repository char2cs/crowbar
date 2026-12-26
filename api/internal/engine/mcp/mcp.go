package mcp

func New(
	version string,
) *Engine {
	return &Engine{version: version}
}
