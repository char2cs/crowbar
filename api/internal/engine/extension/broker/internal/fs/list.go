package fs

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"slices"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"
)

func (files *Files) List(
	scope brokermodel.Scope,
	path string,
) (
	entries []brokermodel.Entry,
	err error,
) {
	err = files.with(scope, path, func(
		root *os.Root,
		rel string,
	) error {
		entries, err = readDir(root, rel)
		return err
	})
	return entries, err
}

func readDir(
	root *os.Root,
	rel string,
) (
	entries []brokermodel.Entry,
	err error,
) {
	dir, err := root.Open(rel)
	if err != nil {
		return nil, fmt.Errorf("fs: list: %w", err)
	}
	defer func() { err = errors.Join(err, dir.Close()) }()
	listed, err := dir.ReadDir(-1)
	if err != nil {
		return nil, fmt.Errorf("fs: list: %w", err)
	}
	for _, item := range listed {
		info, infoErr := item.Info()
		if infoErr != nil {
			return nil, fmt.Errorf("fs: list: %w", infoErr)
		}
		entries = append(entries, entryOf(info))
	}
	slices.SortFunc(entries, func(
		left brokermodel.Entry,
		right brokermodel.Entry,
	) int {
		return cmp.Compare(left.Name, right.Name)
	})
	return entries, nil
}
