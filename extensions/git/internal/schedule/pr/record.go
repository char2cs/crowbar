package pr

type Record struct {
	Branch string `json:"branch"`
	Status Pull   `json:"status"`
}

func (r Record) Of(branch string) Pull {
	if r.Branch != branch {
		return PullNone
	}
	return r.Status
}
