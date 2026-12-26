package fs

import (
	"fmt"
	"time"

	hostfs "github.com/char2cs/crowbar/extensions/git/internal/host/fs"
	entry "github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/clock"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
)

const ModifiedMs = 1700000000000

func NewFiles() (
	files entry.Files,
	source *Fs,
	faults *fault.Fake,
) {
	faults = fault.NewFaults()
	source = NewFs(faults, clock.New(time.UnixMilli(ModifiedMs)))
	return hostfs.New(Table(source)), source, faults
}

func Seeded() (
	files entry.Files,
	err error,
) {
	files, source, _ := NewFiles()
	for _, name := range []string{"/repo/b.txt", "/repo/sub/c.txt"} {
		if err = source.Write(name, []byte("data")); err != nil {
			return nil, fmt.Errorf("fsfake: seed %s: %w", name, err)
		}
	}
	return files, nil
}
