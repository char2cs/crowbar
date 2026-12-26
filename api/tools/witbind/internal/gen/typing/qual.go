package typing

import (
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/kind"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

type Qual struct {
	Owner *model.Interface
}

func (q Qual) Name(t *model.Type) string {
	base := Exported(t.Name)
	if t.Interface == nil || t.Interface == q.Owner {
		return base
	}
	return GoPackage(t.Interface.Name) + "." + base
}

func GoPackage(interfaceName string) string {
	return strings.ReplaceAll(interfaceName, genWordSeparator, "")
}

func IsForeign(
	t *model.Type,
	owner *model.Interface,
) bool {
	named := []kind.Kind{kind.Record, kind.Variant, kind.Enum, kind.Flags}
	return slices.Contains(named, t.Kind) && t.Interface != nil && t.Interface != owner
}
