package witbind

func genParamTypes(member genFunc) (types []*WitType) {
	if member.hasSelf() {
		types = append(types, &WitType{Kind: WitKindBorrow, Elem: member.Resource})
	}
	for _, param := range member.Func.Params {
		types = append(types, param.Type)
	}
	return types
}

func genFlatTotal(
	layout *genLayout,
	types []*WitType,
) (total int) {
	for _, current := range types {
		total += layout.shape(current).Flat
	}
	return total
}
