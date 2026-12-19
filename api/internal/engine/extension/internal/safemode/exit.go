package safemode

import (
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Exit struct {
	At     time.Time
	Blamed []domain.ExtensionID
}

func (e Exit) format() string {
	fields := []string{e.At.UTC().Format(time.RFC3339Nano)}
	for _, id := range e.Blamed {
		fields = append(fields, string(id))
	}
	return strings.Join(fields, " ")
}

func parseSafemodeExit(
	line string,
) (
	exit Exit,
	ok bool,
) {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return Exit{}, false
	}
	at, err := time.Parse(time.RFC3339Nano, fields[0])
	if err != nil {
		return Exit{}, false
	}
	exit.At = at
	for _, field := range fields[1:] {
		exit.Blamed = append(exit.Blamed, domain.ExtensionID(field))
	}
	return exit, true
}
