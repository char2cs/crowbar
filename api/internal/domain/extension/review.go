package extension

type Review[E any] struct {
	Version  string   `json:"version"`
	Entry    E        `json:"entry"`
	Grants   []string `json:"grants"`
	Commands []string `json:"commands"`
	Tools    []string `json:"tools"`
}
