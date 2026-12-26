package log

import "errors"

var ErrSignal = errors.New("log: signals are never written")

func isSignal(
	name string,
) bool {
	switch name {
	case "fs.changed", "decorations.changed", "slot.changed", "timer":
		return true
	}
	return false
}
