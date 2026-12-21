package audit

type Probe interface {
	WorkAtRisk(req RiskRequest) (
		risk Risk,
		err error,
	)
}
