package notice

type Wanted struct {
	Branch     string
	Repository string
}

func (w Wanted) params() (params []Param) {
	params = []Param{{Key: branchParam, Value: w.Branch}}
	if w.Repository == "" {
		return params
	}
	return append(params, Param{Key: repositoryParam, Value: w.Repository})
}
