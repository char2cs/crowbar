package risk

type Assessor interface {
	Assess(query Query) (
		risk Risk,
		err error,
	)
}
