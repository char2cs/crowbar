package search

type Engine struct {
	exclude    []string
	maxResults int
}

func New(
	exclude []string,
	maxResults int,
) *Engine {
	return &Engine{exclude: exclude, maxResults: maxResults}
}
