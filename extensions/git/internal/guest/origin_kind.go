package guest

type OriginKind string

const (
	OriginUser  OriginKind = "user"
	OriginAgent OriginKind = "agent"
	OriginEvent OriginKind = "event"
	OriginPage  OriginKind = "page"
)
