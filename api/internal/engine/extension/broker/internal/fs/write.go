package fs

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const (
	tempSuffixBytes = 8
	tempFlags       = os.O_WRONLY | os.O_CREATE | os.O_EXCL
)

func (files *Files) Write(
	scope brokermodel.Scope,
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

func (files *Files) Mkdir(
	scope brokermodel.Scope,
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

func (files *Files) Remove(
	scope brokermodel.Scope,
	path string,
	depth brokermodel.Depth,
) (
	err error,
) {
	return files.with(scope, path, func(
		root *os.Root,
		rel string,
	) error {
		if rel == "." {
			return model.ErrRootItself
		}
		return removeAt(root, rel, depth)
	})
}

func removeAt(
	root *os.Root,
	rel string,
	depth brokermodel.Depth,
) (
	err error,
) {
	switch depth {
	case brokermodel.DepthSingle:
		err = root.Remove(rel)
	case brokermodel.DepthTree:
		err = root.RemoveAll(rel)
	default:
		return model.ErrInvalidDepth
	}
	if err != nil {
		return fmt.Errorf("fs: remove: %w", err)
	}
	return nil
}

func (files *Files) Rename(
	scope brokermodel.Scope,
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
	if source.root != destination.root {
		return model.ErrCrossRoot
	}
	return files.open(source, func(root *os.Root) error {
		if renameErr := root.Rename(source.rel, destination.rel); renameErr != nil {
			return fmt.Errorf("fs: rename: %w", renameErr)
		}
		return nil
	})
}
