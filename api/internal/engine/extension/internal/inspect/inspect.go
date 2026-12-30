package inspect

func New(
	ports Ports,
) (
	surface Surface,
	standing Standing,
) {
	held := &inspector{ports: ports}
	return Surface{Hook: held, View: held, Target: held, Registry: held, Contribution: held}, held
}
