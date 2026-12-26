package stepverb

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnarg"
)

const (
	envKeyName  = "name"
	envKeyValue = "value"
)

func setEnv(
	args spawnarg.StepArgs,
	plan *spawn.Plan,
) error {
	plan.Env = append(plan.Env, args.String(envKeyName)+"="+args.String(envKeyValue))
	return nil
}
