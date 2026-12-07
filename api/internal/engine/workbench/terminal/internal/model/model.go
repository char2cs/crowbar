package model

func New(
	cols int,
	rows int,
	scrollbackLines int,
) (
	TerminalModel,
	Serializer,
) {
	vm := newVTModel(cols, rows, scrollbackLines, newVTEmu)
	return terminalModelOf(vm), serializeFunc(serializeVT)
}

func terminalModelOf(
	vm *vtModel,
) TerminalModel {
	return TerminalModel{Input: vm, Geometry: vm, Resources: vm, Titled: vm}
}
