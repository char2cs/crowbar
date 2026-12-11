package registry

import "github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"

type Verdict = grant.Verdict

const (
	VerdictApplied        = grant.Applied
	VerdictReviewRequired = grant.ReviewRequired
)
