package operation

type DeleteConsent bool

const (
	KeepWorkAtRisk    DeleteConsent = false
	DiscardWorkAtRisk DeleteConsent = true
)
