package mutate

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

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

func Copy(
	repoPath string,
	sourcePath string,
	destPath string,
) error {
	srcFull, err := safepath.Resolve(repoPath, sourcePath)
	if err != nil {
		return fmt.Errorf("mutate: copy source %s: %w", sourcePath, err)
	}
	destFull, err := safepath.Resolve(repoPath, destPath)
	if err != nil {
		return fmt.Errorf("mutate: copy dest %s: %w", destPath, err)
	}
	destIsSource := destFull == srcFull
	destInsideSource := strings.HasPrefix(destFull, srcFull+string(filepath.Separator))
	if destIsSource || destInsideSource {
		return fmt.Errorf(
			"mutate: copy %s: destination %s is inside the source: %w",
			sourcePath, destPath, fs.ErrInvalid,
		)
	}
	info, err := os.Lstat(srcFull)
	if err != nil {
		return fmt.Errorf("mutate: copy %s: %w", sourcePath, err)
	}
	if _, err := os.Lstat(destFull); err == nil {
		return fmt.Errorf("mutate: copy %s: destination %s: %w", sourcePath, destPath, fs.ErrExist)
	}
	if err := os.MkdirAll(filepath.Dir(destFull), dirPerm); err != nil {
		return fmt.Errorf("mutate: copy mkdirall %s: %w", destPath, err)
	}
	if err := copyNode(srcFull, destFull, info); err != nil {
		return errors.Join(
			fmt.Errorf("mutate: copy %s to %s: %w", sourcePath, destPath, err),
			os.RemoveAll(destFull),
		)
	}
	return nil
}

func copyNode(
	srcFull string,
	destFull string,
	info os.FileInfo,
) error {
	if info.Mode()&os.ModeSymlink != 0 {
		return copySymlink(srcFull, destFull)
	}
	if info.IsDir() {
		return copyDir(srcFull, destFull)
	}
	return copyFileBytes(srcFull, destFull)
}

func copySymlink(
	srcFull string,
	destFull string,
) error {
	target, err := os.Readlink(srcFull)
	if err != nil {
		return fmt.Errorf("readlink %s: %w", srcFull, err)
	}
	return os.Symlink(target, destFull)
}

func copyDir(
	srcFull string,
	destFull string,
) error {
	if err := os.Mkdir(destFull, dirPerm); err != nil {
		return fmt.Errorf("mkdir %s: %w", destFull, err)
	}
	entries, err := os.ReadDir(srcFull)
	if err != nil {
		return fmt.Errorf("read dir %s: %w", srcFull, err)
	}
	for _, entry := range entries {
		if err := copyDirEntry(srcFull, destFull, entry); err != nil {
			return err
		}
	}
	return nil
}

func copyDirEntry(
	srcFull string,
	destFull string,
	entry os.DirEntry,
) error {
	info, err := entry.Info()
	if err != nil {
		return fmt.Errorf("stat %s: %w", entry.Name(), err)
	}
	return copyNode(filepath.Join(srcFull, entry.Name()), filepath.Join(destFull, entry.Name()), info)
}

func copyFileBytes(
	srcFull string,
	destFull string,
) (err error) {
	in, err := os.Open(filepath.Clean(srcFull))
	if err != nil {
		return fmt.Errorf("open %s: %w", srcFull, err)
	}
	defer func() { err = errors.Join(err, in.Close()) }()
	out, err := os.OpenFile(filepath.Clean(destFull), os.O_CREATE|os.O_EXCL|os.O_WRONLY, filePerm)
	if err != nil {
		return fmt.Errorf("create %s: %w", destFull, err)
	}
	if _, err := io.Copy(out, in); err != nil {
		return errors.Join(fmt.Errorf("write %s: %w", destFull, err), out.Close())
	}
	return out.Close()
}

func Rename(
	repoPath string,
	oldPath string,
	newPath string,
) error {
	oldFull, err := safepath.Resolve(repoPath, oldPath)
	if err != nil {
		return fmt.Errorf("mutate: rename old %s: %w", oldPath, err)
	}
	newFull, err := safepath.Resolve(repoPath, newPath)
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
	full, err := safepath.Resolve(repoPath, filePath)
	if err != nil {
		return fmt.Errorf("mutate: delete %s: %w", filePath, err)
	}
	if err := os.RemoveAll(full); err != nil {
		return fmt.Errorf("mutate: delete %s: %w", filePath, err)
	}
	return nil
}
