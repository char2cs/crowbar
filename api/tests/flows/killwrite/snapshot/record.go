package snapshot

type Record struct {
	ID    string `json:"id"`
	Phase string `json:"phase"`

	Working bool `json:"working"`
}

func (r Record) Pending() bool {
	return r.Phase == ""
}
