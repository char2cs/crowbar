package decoration

type Snapshot struct {
	Revision uint64  `json:"revision"`
	Entries  []Entry `json:"entries"`
}
