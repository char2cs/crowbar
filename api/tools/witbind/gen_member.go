package witbind

import "fmt"

type genMember struct {
	Go     string
	Key    string
	Offset int
}

func genMembersOf(
	layout *genLayout,
	t *WitType,
) (members []genMember) {
	names, types := genMemberSources(t)
	offsets, _ := layout.offsets(types)
	for index, current := range types {
		members = append(members, genMember{Go: names[index], Key: genKey(current), Offset: offsets[index]})
	}
	return members
}

func genMemberSources(t *WitType) (
	names []string,
	types []*WitType,
) {
	if t.Kind == WitKindTuple {
		for index, elem := range t.Elems {
			names = append(names, fmt.Sprintf(genTupleField, index))
			types = append(types, elem)
		}
		return names, types
	}
	for _, field := range t.Fields {
		names = append(names, genExported(field.Name))
		types = append(types, field.Type)
	}
	return names, types
}
