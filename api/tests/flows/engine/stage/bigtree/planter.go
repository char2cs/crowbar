package bigtree

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
)

const (
	EditedName    = "g000/edited.txt"
	EditedToken   = "crowbar-edited-needle"
	KeptName      = "g000/kept.txt"
	KeptToken     = "crowbar-kept-needle"
	LooseName     = "scratch/loose.txt"
	LooseToken    = "crowbar-loose-needle"
	HiddenName    = "scratch/toolcache/entry.txt"
	HiddenToken   = "crowbar-hidden-needle"
	LogName       = "logs/only.bak00"
	ignoreName    = ".gitignore"
	selfIgnore    = "scratch/toolcache/.gitignore"
	groupSize     = 100
	nestedIgnores = 10
	rootPatterns  = 83
	fileMode      = 0o600
)

func Plant(
	dir string,
	shape Shape,
) error {
	folders := folderNames(shape.Folders)
	files := map[string]string{ignoreName: rootIgnore()}
	for group := range min(nestedIgnores, len(folders)/groupSize) {
		files[filepath.Join(folders[group*groupSize], ignoreName)] = fmt.Sprintf("*.cache%02d\n", group)
	}
	if len(folders) > 0 {
		files[EditedName] = EditedToken + "\n"
		files[KeptName] = KeptToken + "\n"
	}
	for index := 0; len(files) < shape.Files && len(folders) > 0; index++ {
		name := filepath.Join(folders[index%len(folders)], fmt.Sprintf("f%d.txt", index/len(folders)))
		files[name] = name + "\n"
	}
	for _, folder := range folders {
		if err := os.MkdirAll(filepath.Join(dir, folder), sandbox.DirMode); err != nil {
			return fmt.Errorf("plant: create %s: %w", folder, err)
		}
	}
	return write(dir, files)
}

func PlantUntracked(dir string) error {
	return write(dir, map[string]string{
		LooseName:  LooseToken + "\n",
		HiddenName: HiddenToken + "\n",
		LogName:    "ignored\n",
		selfIgnore: "*\n",
	})
}

func folderNames(count int) (names []string) {
	names = make([]string, 0, count)
	for index := range count {
		group := fmt.Sprintf("g%03d", index/groupSize)
		if index%groupSize == 0 {
			names = append(names, group)
			continue
		}
		names = append(names, filepath.Join(group, fmt.Sprintf("d%02d", index%groupSize)))
	}
	return names
}

func rootIgnore() string {
	var lines strings.Builder
	for index := range rootPatterns {
		fmt.Fprintf(&lines, "*.bak%02d\n", index)
	}
	return lines.String()
}

func write(
	dir string,
	files map[string]string,
) error {
	for name, body := range files {
		target := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(target), sandbox.DirMode); err != nil {
			return fmt.Errorf("plant: create %s: %w", filepath.Dir(name), err)
		}
		if err := os.WriteFile(target, []byte(body), fileMode); err != nil {
			return fmt.Errorf("plant: write %s: %w", name, err)
		}
	}
	return nil
}
