package discard

type Risks interface {
	Assess(query RiskQuery) (
		risk Risk,
		err error,
	)
}
