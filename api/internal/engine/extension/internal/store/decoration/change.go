package decoration

type Change struct {
	Revision uint64  `json:"revision"`
	Changed  []Entry `json:"changed,omitempty"`
	Removed  []Key   `json:"removed,omitempty"`
}
