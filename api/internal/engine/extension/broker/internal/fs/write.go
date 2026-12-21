package fs

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/tree"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/argument"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/rejection"
)

const (
	tempSuffixBytes = 8
	tempFlags       = os.O_WRONLY | os.O_CREATE | os.O_EXCL
)

func (files *jail) Write(
	scope tree.Scope,
	path string,
	data []byte,
) (
	err error,
) {
	return files.with(scope, path, func(
		root *os.Root,
		rel string,
	) error {
		return replace(root, rel, data)
	})
}

func replace(
	root *os.Root,
	rel string,
	data []byte,
) (
	err error,
) {
	temp, err := tempName(rel)
	if err != nil {
		return err
	}
	if err = writeTemp(root, temp, data, modeOf(root, rel)); err != nil {
		return errors.Join(err, root.Remove(temp))
	}
	if err = root.Rename(temp, rel); err != nil {
		return errors.Join(fmt.Errorf("fs: write: rename: %w", err), root.Remove(temp))
	}
	return nil
}

func modeOf(
	root *os.Root,
	rel string,
) (
	mode os.FileMode,
) {
	info, err := root.Stat(rel)
	if err != nil {
		return defaultFile
	}
	return info.Mode().Perm()
}

func tempName(
	rel string,
) (
	name string,
	err error,
) {
	suffix := make([]byte, tempSuffixBytes)
	if _, err = rand.Read(suffix); err != nil {
		return "", fmt.Errorf("fs: write: temp name: %w", err)
	}
	return filepath.Join(filepath.Dir(rel), "."+filepath.Base(rel)+".tmp-"+hex.EncodeToString(suffix)), nil
}

func writeTemp(
	root *os.Root,
	temp string,
	data []byte,
	mode os.FileMode,
) (
	err error,
) {
	file, err := root.OpenFile(temp, tempFlags, mode)
	if err != nil {
		return fmt.Errorf("fs: write: create: %w", err)
	}
	if err = file.Chmod(mode); err == nil {
		_, err = file.Write(data)
	}
	if err == nil {
		err = file.Sync()
	}
	if err = errors.Join(err, file.Close()); err != nil {
		return fmt.Errorf("fs: write: %w", err)
	}
	return nil
}

func (files *jail) Mkdir(
	scope tree.Scope,
	path string,
) (
	err error,
) {
	return files.with(scope, path, func(
		root *os.Root,
		rel string,
	) error {
		if mkdirErr := root.MkdirAll(rel, defaultDir); mkdirErr != nil {
			return fmt.Errorf("fs: mkdir: %w", mkdirErr)
		}
		return nil
	})
}

func (files *jail) Remove(
	scope tree.Scope,
	path string,
	depth tree.Depth,
) (
	err error,
) {
	return files.with(scope, path, func(
		root *os.Root,
		rel string,
	) error {
		if rel == "." {
			return rejection.ErrRootItself
		}
		return removeAt(root, rel, depth)
	})
}

func removeAt(
	root *os.Root,
	rel string,
	depth tree.Depth,
) (
	err error,
) {
	switch depth {
	case tree.DepthSingle:
		err = root.Remove(rel)
	case tree.DepthTree:
		err = root.RemoveAll(rel)
	default:
		return argument.ErrInvalidDepth
	}
	if err != nil {
		return fmt.Errorf("fs: remove: %w", err)
	}
	return nil
}

func (files *jail) Rename(
	scope tree.Scope,
	from string,
	to string,
) (
	err error,
) {
	source, err := files.resolve(scope, from)
	if err != nil {
		return err
	}
	destination, err := files.resolve(scope, to)
	if err != nil {
		return err
	}
	if source.Root != destination.Root {
		return rejection.ErrCrossRoot
	}
	return files.open(source, func(root *os.Root) error {
		if renameErr := root.Rename(source.Rel, destination.Rel); renameErr != nil {
			return fmt.Errorf("fs: rename: %w", renameErr)
		}
		return nil
	})
}
