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

func Copy(
	repoPath string,
	sourcePath string,
	destPath string,
) error {
	srcFull, err := safepath.ResolveEntry(repoPath, sourcePath)
	if err != nil {
		return fmt.Errorf("mutate: copy source %s: %w", sourcePath, err)
	}
	destFull, err := safepath.ResolveEntry(repoPath, destPath)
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
	return copyFileKeepingMode(srcFull, destFull, info.Mode().Perm())
}

func copyFileKeepingMode(
	srcFull string,
	destFull string,
	perm os.FileMode,
) error {
	if err := copyFileBytes(srcFull, destFull); err != nil {
		return err
	}
	if err := os.Chmod(destFull, perm); err != nil {
		return fmt.Errorf("chmod %s: %w", destFull, err)
	}
	return nil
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
