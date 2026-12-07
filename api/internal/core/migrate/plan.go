package migrate

type Plan struct {
	Actions       []Action
	RewritesState bool
	BacksUp       []string
}

func (p Plan) Empty() bool {
	return len(p.Actions) == 0
}
