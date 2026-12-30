package notice

type Review[E any] struct {
	Version  string   `json:"version"`
	Entry    E        `json:"entry"`
	Current  E        `json:"current"`
	Grants   []string `json:"grants"`
	Commands []string `json:"commands"`
	Tools    []string `json:"tools"`
	Digest   string   `json:"digest"`
}
