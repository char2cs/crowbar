package identity

import "fmt"

const (
	minGroup   = 2
	stampLabel = "%d.%06d"
)

type Process struct {
	Group int    `json:"group"`
	Start string `json:"start"`
	Boot  string `json:"boot"`
}

func Capture(
	pid int,
) (
	rec Process,
	alive bool,
	err error,
) {
	start, alive, err := startTime(pid)
	if err != nil || !alive {
		return Process{}, false, err
	}
	boot, err := BootID()
	if err != nil {
		return Process{}, false, err
	}
	return Process{Group: pid, Start: start, Boot: boot}, true, nil
}

func (r Process) Valid() (ok bool) {
	return r.Group >= minGroup && r.Start != "" && r.Boot != ""
}

func (r Process) Owned(
	boot string,
) (
	owned bool,
) {
	start, alive, err := startTime(r.Group)
	if err != nil || !alive {
		return false
	}
	return r.Boot == boot && r.Start == start
}

func (r Process) Replaced() (replaced bool) {
	start, alive, err := startTime(r.Group)
	if err != nil {
		return true
	}
	return alive && r.Start != start
}

func (r Process) String() (text string) {
	return fmt.Sprintf("group %d", r.Group)
}
