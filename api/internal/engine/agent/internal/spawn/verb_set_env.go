package spawn

import (
	modelspawn "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
)

const (
	envKeyName  = "name"
	envKeyValue = "value"
)

func setEnv(
	args stepArgs,
	plan *modelspawn.Plan,
) error {
	plan.Env = append(plan.Env, args.String(envKeyName)+"="+args.String(envKeyValue))
	return nil
}
