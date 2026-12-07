package migration

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

const corpusLayout = 1

func writeCorpusFiles(
	home string,
	world corpusWorld,
) error {
	for _, dir := range world.dirs {
		if err := os.MkdirAll(dir, corpusDirMode); err != nil {
			return fmt.Errorf("corpus: create %s: %w", dir, err)
		}
	}
	for _, file := range world.files {
		path := filepath.Join(home, file.path)
		if err := os.MkdirAll(filepath.Dir(path), corpusDirMode); err != nil {
			return fmt.Errorf("corpus: create %s: %w", filepath.Dir(path), err)
		}
		if err := os.WriteFile(path, file.data, corpusFileMode); err != nil {
			return fmt.Errorf("corpus: write %s: %w", path, err)
		}
	}
	layout := []byte(strconv.Itoa(corpusLayout) + "\n")
	if err := os.WriteFile(filepath.Join(home, "LAYOUT"), layout, corpusFileMode); err != nil {
		return fmt.Errorf("corpus: write LAYOUT: %w", err)
	}
	return nil
}
