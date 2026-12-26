package condition

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

var ErrUnknownListener = errors.New("scenario: unknown listener")

type Listener string

const (
	ListenerUnix Listener = "unix"
	ListenerTCP  Listener = "tcp"
	ListenerTLS  Listener = "tls"
)

func Listeners() []Listener {
	return []Listener{ListenerUnix, ListenerTCP, ListenerTLS}
}

func (l Listener) Validate() error {
	if slices.Contains(Listeners(), l) {
		return nil
	}
	return fmt.Errorf("validate listener: %q, allowed %s: %w", string(l), JoinNames(Listeners()), ErrUnknownListener)
}

func JoinNames[T ~string](
	names []T,
) string {
	texts := make([]string, 0, len(names))
	for _, name := range names {
		texts = append(texts, string(name))
	}
	return strings.Join(texts, ", ")
}
