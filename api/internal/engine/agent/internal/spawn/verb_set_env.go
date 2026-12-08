package spawn

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

const (
	envKeyName  = "name"
	envKeyValue = "value"
)

func setEnv(
	args stepArgs,
	plan *model.SpawnPlan,
) error {
	plan.Env = append(plan.Env, args.String(envKeyName)+"="+args.String(envKeyValue))
	return nil
}
