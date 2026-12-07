package toolset

import "github.com/char2cs/crowbar/api/internal/domain/problem"

var ErrToolsDisabled = problem.New(
	problem.Forbidden,
	"Crowbar's tools are switched off for this provider "+
		"(Settings → Providers → Tools); no tool call will be served",
)
