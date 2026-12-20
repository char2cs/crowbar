package layout

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/gotype"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/text"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/kind"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

type Member struct {
	Go     string
	Key    string
	Offset int
}

func MembersOf(
	geometry *Layout,
	t *model.Type,
) (members []Member) {
	names, types := genMemberSources(t)
	offsets, _ := geometry.Offsets(types)
	for index, current := range types {
		members = append(members, Member{Go: names[index], Key: gotype.Key(current), Offset: offsets[index]})
	}
	return members
}

func genMemberSources(t *model.Type) (
	names []string,
	types []*model.Type,
) {
	if t.Kind == kind.Tuple {
		for index, elem := range t.Elems {
			names = append(names, fmt.Sprintf(text.TupleField, index))
			types = append(types, elem)
		}
		return names, types
	}
	for _, field := range t.Fields {
		names = append(names, gotype.Exported(field.Name))
		types = append(types, field.Type)
	}
	return names, types
}
