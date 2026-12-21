package lookup

type EffortLookup interface {
	Efforts(
		id string,
		model string,
	) []string
	DefaultEffort(
		id string,
		model string,
	) string
}
