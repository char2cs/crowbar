package seed

import (
	"fmt"
	"io/fs"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/extension/bundle"
)

const (
	packageSuffix = ".crowbar-ext"
	wordsInALine  = 4
	nameWord      = 0
	startWord     = 1
	onAtStart     = "on"
	offAtStart    = "off"
)

func Read(
	index string,
	packages fs.FS,
) (
	read bundle.Bundle,
	err error,
) {
	for line := range strings.Lines(index) {
		read, err = withLine(packages, read, strings.TrimSpace(line))
		if err != nil {
			return nil, err
		}
	}
	return read, nil
}

func withLine(
	files fs.FS,
	read bundle.Bundle,
	line string,
) (
	grown bundle.Bundle,
	err error,
) {
	if line == "" {
		return read, nil
	}
	member, err := memberOf(line)
	if err != nil {
		return nil, fmt.Errorf("bundled: line %q: %w", line, err)
	}
	if read.Holds(member.ID) {
		return nil, fmt.Errorf("bundled: %s is listed twice", member.ID)
	}
	member.Package, err = fs.ReadFile(files, member.ID.String()+packageSuffix)
	if err != nil {
		return nil, fmt.Errorf("bundled: package of %s: %w", member.ID, err)
	}
	return append(read, member), nil
}

func memberOf(
	line string,
) (
	member bundle.Entry,
	err error,
) {
	words := strings.Fields(line)
	if len(words) != wordsInALine {
		return member, fmt.Errorf("want a name, %s or %s, a version and a checksum", onAtStart, offAtStart)
	}
	name, start := words[nameWord], words[startWord]
	if start != onAtStart && start != offAtStart {
		return member, fmt.Errorf("want %s or %s, not %s", onAtStart, offAtStart, start)
	}
	member.OnAtStart = start == onAtStart
	member.ID, err = extension.NewID(name)
	return member, err
}
