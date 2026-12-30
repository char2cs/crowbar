package update

func New(
	ports Ports,
) (
	intake Intake,
	recovery Recovery,
) {
	applying := &applier{ports: ports}
	return &installer{applier: applying}, applying
}
