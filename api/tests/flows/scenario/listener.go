package scenario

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

func listeners() []Listener {
	return []Listener{ListenerUnix, ListenerTCP, ListenerTLS}
}

func (l Listener) Validate() error {
	if slices.Contains(listeners(), l) {
		return nil
	}
	return fmt.Errorf("validate listener: %q, allowed %s: %w", string(l), joinNames(listeners()), ErrUnknownListener)
}

func joinNames[T ~string](
	names []T,
) string {
	texts := make([]string, 0, len(names))
	for _, name := range names {
		texts = append(texts, string(name))
	}
	return strings.Join(texts, ", ")
}
