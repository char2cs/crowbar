package record

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/kind"

	layoutpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/gen/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/typing"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

type recordMember struct {
	Go     string
	Key    string
	Offset int
}

func genMembersOf(
	layout *layoutpkg.Layout,
	t *model.Type,
) (members []recordMember) {
	names, types := genMemberSources(t)
	offsets, _ := layout.Offsets(types)
	for index, current := range types {
		members = append(members, recordMember{Go: names[index], Key: typing.Key(current), Offset: offsets[index]})
	}
	return members
}

func genMemberSources(t *model.Type) (
	names []string,
	types []*model.Type,
) {
	if t.Kind == kind.Tuple {
		for index, elem := range t.Elems {
			names = append(names, fmt.Sprintf(genTupleField, index))
			types = append(types, elem)
		}
		return names, types
	}
	for _, field := range t.Fields {
		names = append(names, typing.Exported(field.Name))
		types = append(types, field.Type)
	}
	return names, types
}
