package event

type Routing interface {
	EventSurfaces(
		kind string,
	) []string
	OutboundCall(
		kind string,
		values map[string]string,
	) (
		wire string,
		payload map[string]string,
		ok bool,
	)
}
