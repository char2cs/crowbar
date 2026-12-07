package grant

type Verdict string

const (
	Applied        Verdict = "applied"
	ReviewRequired Verdict = "review-required"
)
