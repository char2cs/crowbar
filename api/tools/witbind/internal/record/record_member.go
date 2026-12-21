package record

import (
	"fmt"

	layoutpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/typing"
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
	if t.Kind == model.KindTuple {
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
