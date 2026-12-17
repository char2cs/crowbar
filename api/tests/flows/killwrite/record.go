package killwrite

type Record struct {
	ID    string `json:"id"`
	Phase string `json:"phase"`
}

func (r Record) Pending() bool {
	return r.Phase == ""
}
