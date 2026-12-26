package link

type Listing struct {
	Action string
	Args   map[string]any
	List   func(action string, body []byte) []string
}
