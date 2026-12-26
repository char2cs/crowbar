package function

import (
	layoutpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/gen/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/kind"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

func ParamTypes(member Func) (types []*model.Type) {
	if member.HasSelf() {
		types = append(types, &model.Type{Kind: kind.Borrow, Elem: member.Resource})
	}
	for _, param := range member.Func.Params {
		types = append(types, param.Type)
	}
	return types
}

func FlatTotal(
	layout *layoutpkg.Layout,
	types []*model.Type,
) (total int) {
	for _, current := range types {
		total += layout.Shape(current).Flat
	}
	return total
}
