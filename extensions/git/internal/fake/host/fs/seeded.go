package fsfake

import (
	"fmt"

	entry "github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
)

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
