package lifecycle

import (
	"maps"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

const splitPartCount = 2

func PermissionVars(
	d *spawn.AliasDescriptor,
	level string,
) map[string]string {
	if d == nil || d.PermissionLevels == nil {
		return nil
	}
	return d.PermissionLevels.Levels[level].Vars
}

func PermissionVarsAfterLeaving(
	d *spawn.AliasDescriptor,
	level string,
) map[string]string {
	if d == nil || d.PermissionLevels == nil {
		return nil
	}
	declared := d.PermissionLevels.Levels[level]
	if len(declared.VarsAfterLeave) == 0 {
		return declared.Vars
	}
	vars := maps.Clone(declared.Vars)
	if vars == nil {
		vars = map[string]string{}
	}
	maps.Copy(vars, declared.VarsAfterLeave)
	return vars
}

func ModelParts(
	d *spawn.AliasDescriptor,
	id string,
) map[string]string {
	if !declaresSplit(d) {
		return nil
	}
	split := d.Model.IDSplit
	head, tail, found := strings.Cut(id, split.Sep)
	if !found || len(split.Names) < splitPartCount {
		return nil
	}
	return map[string]string{split.Names[0]: head, split.Names[1]: tail}
}

func declaresSplit(
	d *spawn.AliasDescriptor,
) bool {
	if d == nil || d.Model == nil {
		return false
	}
	return d.Model.IDSplit != nil
}
