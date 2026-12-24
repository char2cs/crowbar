package storage

import (
	"errors"
	"fmt"
	"strings"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
)

const keyRoot = "notices/"

type notices struct {
	store kv.Client
	draw  func(string, notice.Notice) error
	find  func(string) error
}

func NewNotices(
	imports kv.Imports,
	draw func(string, notice.Notice) error,
	find func(string) error,
) notice.Store {
	return &notices{store: kv.New(imports), draw: draw, find: find}
}

func (n *notices) Set(
	thread string,
	value notice.Notice,
) error {
	encoded, err := codec.EncodeJSON(value)
	if err != nil {
		return fmt.Errorf("storage: notices: encode %s: %w", thread, err)
	}
	if err = n.store.Set(keyRoot+thread, encoded, cm.None[uint64]()); err != nil {
		return fmt.Errorf("storage: notices: keep %s: %w", thread, err)
	}
	return n.show(thread, value)
}

func (n *notices) Get(thread string) (
	value notice.Notice,
	found bool,
	err error,
) {
	current, found, err := n.store.Get(keyRoot + thread)
	if err != nil {
		return notice.Notice{}, false, fmt.Errorf("storage: notices: read %s: %w", thread, err)
	}
	if !found {
		return notice.Notice{}, false, nil
	}
	if err = codec.DecodeJSON(current.Value, &value); err != nil {
		return notice.Notice{}, false, fmt.Errorf("storage: notices: decode %s: %w", thread, err)
	}
	return value, true, nil
}

func (n *notices) Replay(space string) error {
	keys, err := n.store.List(keyRoot)
	if err != nil {
		return fmt.Errorf("storage: notices: list: %w", err)
	}
	var failures []error
	for _, key := range keys {
		failures = append(failures, n.replayOne(space, strings.TrimPrefix(key, keyRoot)))
	}
	return errors.Join(failures...)
}

func (n *notices) replayOne(
	space string,
	thread string,
) error {
	value, found, err := n.Get(thread)
	if err != nil {
		return err
	}
	elsewhere := !found || value.Space != space
	if elsewhere {
		return nil
	}
	err = n.find(thread)
	if err == nil {
		return n.show(thread, value)
	}
	if problem.AsError(err).Kind != problem.KindNotFound {
		return fmt.Errorf("storage: notices: find %s: %w", thread, err)
	}
	if err = n.store.Delete(keyRoot+thread, cm.None[uint64]()); err != nil {
		return fmt.Errorf("storage: notices: forget %s: %w", thread, err)
	}
	return nil
}

func (n *notices) show(
	thread string,
	value notice.Notice,
) error {
	if err := n.draw(thread, value); err != nil {
		return fmt.Errorf("storage: notices: show %s: %w", thread, err)
	}
	return nil
}
