package release

type Compat string

const (
	CompatSupported  Compat = "supported"
	CompatNeedsNewer Compat = "needs-newer"
)
