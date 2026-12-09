package discovery

type modelItemMapping struct {
	KeepWhen    *modelFieldMatch
	OrderBy     string
	DefaultWhen *modelFieldMatch
	Item        modelItemShape
}
