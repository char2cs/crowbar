package hunk

func HeaderAfter(
	header string,
	lines ...string,
) (
	rest string,
	taken string,
	entered bool,
) {
	start, entered := enter([]byte(header))
	at := start
	for _, line := range lines {
		at = at.past([]byte(line))
	}
	return at.rest(), start.until(at), entered
}
