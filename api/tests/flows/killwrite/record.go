package killwrite

const phaseDormant = "dormant"

type Record struct {
	ID    string `json:"id"`
	Phase string `json:"phase"`
}

func (r Record) Pending() bool {
	return r.Phase == phaseDormant
}
