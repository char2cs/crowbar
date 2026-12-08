package containment

import (
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type SafemodeExit struct {
	At     time.Time
	Blamed []domain.ExtensionID
}

func (e SafemodeExit) format() string {
	fields := []string{e.At.UTC().Format(time.RFC3339Nano)}
	for _, id := range e.Blamed {
		fields = append(fields, string(id))
	}
	return strings.Join(fields, " ")
}

func parseSafemodeExit(
	line string,
) (
	exit SafemodeExit,
	ok bool,
) {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return SafemodeExit{}, false
	}
	at, err := time.Parse(time.RFC3339Nano, fields[0])
	if err != nil {
		return SafemodeExit{}, false
	}
	exit.At = at
	for _, field := range fields[1:] {
		exit.Blamed = append(exit.Blamed, domain.ExtensionID(field))
	}
	return exit, true
}
