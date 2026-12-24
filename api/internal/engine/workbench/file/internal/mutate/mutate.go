package mutate

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/safepath"
)

const (
	dirPerm  os.FileMode = 0o700
	filePerm os.FileMode = 0o600
)

func CreateFile(
	repoPath string,
	filePath string,
) error {
	full, err := safepath.Resolve(repoPath, filePath)
	if err != nil {
		return fmt.Errorf("mutate: create %s: %w", filePath, err)
	}
	if err := os.MkdirAll(filepath.Dir(full), dirPerm); err != nil {
		return fmt.Errorf("mutate: mkdir %s: %w", filePath, err)
	}
	f, err := os.OpenFile(filepath.Clean(full), os.O_CREATE|os.O_EXCL, filePerm)
	if err != nil {
		return fmt.Errorf("mutate: create %s: %w", filePath, err)
	}
	return f.Close()
}

func CreateDir(
	repoPath string,
	dirPath string,
) error {
	full, err := safepath.Resolve(repoPath, dirPath)
	if err != nil {
		return fmt.Errorf("mutate: mkdir %s: %w", dirPath, err)
	}
	if err := os.MkdirAll(full, dirPerm); err != nil {
		return fmt.Errorf("mutate: mkdir %s: %w", dirPath, err)
	}
	return nil
}

func Rename(
	repoPath string,
	oldPath string,
	newPath string,
) error {
	oldFull, err := safepath.ResolveEntry(repoPath, oldPath)
	if err != nil {
		return fmt.Errorf("mutate: rename old %s: %w", oldPath, err)
	}
	newFull, err := safepath.ResolveEntry(repoPath, newPath)
	if err != nil {
		return fmt.Errorf("mutate: rename new %s: %w", newPath, err)
	}
	if destinationOccupied(oldFull, newFull) {
		return fmt.Errorf("mutate: rename %s→%s: destination %s: %w", oldPath, newPath, newFull, fs.ErrExist)
	}
	if err := os.MkdirAll(filepath.Dir(newFull), dirPerm); err != nil {
		return fmt.Errorf("mutate: rename mkdirall %s: %w", newPath, err)
	}
	if err := os.Rename(oldFull, newFull); err != nil {
		return fmt.Errorf("mutate: rename %s→%s: %w", oldPath, newPath, err)
	}
	return nil
}

func destinationOccupied(
	oldFull string,
	newFull string,
) bool {
	destInfo, err := os.Lstat(newFull)
	if err != nil {
		return false
	}
	srcInfo, err := os.Lstat(oldFull)
	return err != nil || !os.SameFile(srcInfo, destInfo)
}

func Delete(
	repoPath string,
	filePath string,
) error {
	full, err := safepath.ResolveEntry(repoPath, filePath)
	if err != nil {
		return fmt.Errorf("mutate: delete %s: %w", filePath, err)
	}
	if err := os.RemoveAll(full); err != nil {
		return fmt.Errorf("mutate: delete %s: %w", filePath, err)
	}
	return nil
}
