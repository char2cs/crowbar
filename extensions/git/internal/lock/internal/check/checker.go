package check

type checker struct {
	records Loader
}

func New(records Loader) Gate {
	return checker{records: records}
}
