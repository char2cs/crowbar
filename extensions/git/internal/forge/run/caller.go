package run

import (
	forgepull "github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
)

type Caller interface {
	Run(call Call) (
		stdout string,
		err error,
	)
	BranchPull(
		cwd string,
		branch string,
		pulls []forgepull.Pull,
	) (
		info *forgepull.PRInfo,
		err error,
	)
}
