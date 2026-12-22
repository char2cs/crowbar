package corpus

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/draft"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/database"
)

const corpusLayout = 1

func writeCorpusFiles(
	home string,
	world draft.World,
) error {
	for _, dir := range world.Dirs {
		if err := os.MkdirAll(dir, database.DirMode); err != nil {
			return fmt.Errorf("corpus: create %s: %w", dir, err)
		}
	}
	for _, file := range world.Files {
		path := filepath.Join(home, file.Path)
		if err := os.MkdirAll(filepath.Dir(path), database.DirMode); err != nil {
			return fmt.Errorf("corpus: create %s: %w", filepath.Dir(path), err)
		}
		if err := os.WriteFile(path, file.Data, database.FileMode); err != nil {
			return fmt.Errorf("corpus: write %s: %w", path, err)
		}
	}
	layout := []byte(strconv.Itoa(corpusLayout) + "\n")
	if err := os.WriteFile(filepath.Join(home, "LAYOUT"), layout, database.FileMode); err != nil {
		return fmt.Errorf("corpus: write LAYOUT: %w", err)
	}
	return nil
}
