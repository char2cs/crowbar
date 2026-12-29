package tool

import "time"

const coreServers = 1

type Limits struct {
	ProviderID  string
	DisplayName string
	Servers     int
	Wait        time.Duration
}

func (l Limits) Extensions() int {
	return l.Servers - coreServers
}

func (l Limits) LeavesOut(
	place int,
) bool {
	return l.Servers > 0 && place >= l.Extensions()
}
