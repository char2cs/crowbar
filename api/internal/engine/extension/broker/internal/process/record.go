package process

import "fmt"

const (
	minGroup   = 2
	stampLabel = "%d.%06d"
)

type record struct {
	Group int    `json:"group"`
	Start string `json:"start"`
	Boot  string `json:"boot"`
}

func capture(
	pid int,
) (
	rec record,
	alive bool,
	err error,
) {
	start, alive, err := startTime(pid)
	if err != nil || !alive {
		return record{}, false, err
	}
	boot, err := bootID()
	if err != nil {
		return record{}, false, err
	}
	return record{Group: pid, Start: start, Boot: boot}, true, nil
}

func (r record) valid() (ok bool) {
	return r.Group >= minGroup && r.Start != "" && r.Boot != ""
}

func (r record) owned(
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

func (r record) replaced() (replaced bool) {
	start, alive, err := startTime(r.Group)
	if err != nil {
		return true
	}
	return alive && r.Start != start
}

func (r record) String() (text string) {
	return fmt.Sprintf("group %d", r.Group)
}
