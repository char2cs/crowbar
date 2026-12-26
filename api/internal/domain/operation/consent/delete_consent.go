package consent

type DeleteConsent bool

const (
	KeepWorkAtRisk    DeleteConsent = false
	DiscardWorkAtRisk DeleteConsent = true
)
