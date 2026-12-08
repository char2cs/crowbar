package mcpinject

type Listener interface {
	URL() (
		string,
		error,
	)
}
