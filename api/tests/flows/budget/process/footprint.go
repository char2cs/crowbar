package process

type footprint struct {
	running   int64
	restarted int64
}

func (f footprint) over(
	clean footprint,
) int64 {
	return max(f.running-clean.running, f.restarted-clean.restarted)
}
