package alarm

func New(
	ports Ports,
) (
	setter Setter,
	kept Kept,
	upkeep Upkeep,
) {
	built := &clockwork{ports: ports, changed: make(chan struct{}, 1)}
	return built, built, built
}
