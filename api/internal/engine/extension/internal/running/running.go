package running

func New(
	ports Ports,
) (
	instances Instances,
	guard Guard,
) {
	marked := &marker{ports: ports}
	return &starter{ports: ports, guard: marked.Standard}, marked
}
