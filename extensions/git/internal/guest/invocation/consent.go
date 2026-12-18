package invocation

type Consent string

const (
	ConsentNone    Consent = ""
	ConsentKeep    Consent = "keep-work-at-risk"
	ConsentDiscard Consent = "discard-work-at-risk"
)
