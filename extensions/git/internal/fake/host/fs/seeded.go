package fsfake

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/host/fs"
)

func Seeded() (
	files fs.Files,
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
