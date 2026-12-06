package registry

type Report struct {
	Overall      Tally
	Areas        map[string]Tally
	Destinations map[Destination]Tally
}
