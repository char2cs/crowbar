package storm

type listing struct {
	action string
	args   map[string]any
	list   func(action string, body []byte) []string
}
