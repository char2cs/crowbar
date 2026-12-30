package follow

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	linkHops      = 40
	currentDir    = "."
	parentDir     = ".."
	pathSeparator = string(filepath.Separator)
)

type chain struct {
	entries []string
	stands  []os.FileInfo
	at      string
	present bool
	hops    int
}

func resolve(
	path string,
) (
	found chain,
) {
	clean := filepath.Clean(path)
	volume := filepath.VolumeName(clean)
	found = chain{at: volume + pathSeparator}
	pending, open := segments(clean[len(volume):]), true
	for open && len(pending) > 0 {
		found, pending, open = found.enter(pending[0], pending[1:])
	}
	found.present = open
	return found
}

func segments(
	path string,
) []string {
	return strings.FieldsFunc(filepath.ToSlash(path), func(r rune) bool { return r == '/' })
}

func (c chain) enter(
	name string,
	rest []string,
) (
	next chain,
	pending []string,
	open bool,
) {
	if name == currentDir {
		return c, rest, true
	}
	if name == parentDir {
		c.at = filepath.Dir(c.at)
		return c, rest, true
	}
	entry := filepath.Join(c.at, name)
	c.entries = append(c.entries, entry)
	info, err := os.Lstat(entry)
	if err != nil {
		return c, nil, false
	}
	c.stands = append(c.stands, info)
	if info.Mode()&fs.ModeSymlink != 0 {
		return c.through(entry, rest)
	}
	if !info.IsDir() {
		return c, nil, false
	}
	c.at = entry
	return c, rest, true
}

func (c chain) through(
	link string,
	rest []string,
) (
	next chain,
	pending []string,
	open bool,
) {
	c.hops++
	target, err := os.Readlink(link)
	if err != nil || c.hops > linkHops {
		return c, nil, false
	}
	if filepath.IsAbs(target) {
		volume := filepath.VolumeName(target)
		c.at, target = volume+pathSeparator, target[len(volume):]
	}
	return c, slices.Concat(segments(target), rest), true
}

func (c chain) same(
	other chain,
) bool {
	named := c.at == other.at && c.present == other.present && slices.Equal(c.entries, other.entries)
	return named && slices.EqualFunc(c.stands, other.stands, unchanged)
}

func unchanged(
	was os.FileInfo,
	is os.FileInfo,
) bool {
	return os.SameFile(was, is) && was.Mode() == is.Mode()
}
