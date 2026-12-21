package storage

import (
	"errors"
	"maps"
	"slices"
	"strings"

	"go.bytecodealliance.org/cm"

	witstorage "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	kv "github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
)

type Storage struct {
	faults  *fault.Fake
	entries map[string]Entry
	blobs   map[string][]byte
	racing  map[string][]byte
}

func NewStorage(faults *fault.Fake) *Storage {
	return &Storage{
		faults:  faults,
		entries: map[string]Entry{},
		blobs:   map[string][]byte{},
		racing:  map[string][]byte{},
	}
}

func SetOp(
	key string,
	value []byte,
	ifRevision *uint64,
) Op {
	return Op{Key: key, Value: value, IfRevision: ifRevision}
}

func DeleteOp(
	key string,
	ifRevision *uint64,
) Op {
	return Op{Key: key, IfRevision: ifRevision, Removes: true}
}

func (s *Storage) RaceWrite(
	key string,
	value []byte,
) {
	s.racing[key] = slices.Clone(value)
}

func (s *Storage) Get(key string) (
	entry Entry,
	found bool,
	err error,
) {
	if err = s.faults.Trip(fault.CallStorageGet); err != nil {
		return Entry{}, false, err
	}
	entry, found = s.entries[key]
	entry.Value = slices.Clone(entry.Value)
	return entry, found, nil
}

func (s *Storage) Set(
	key string,
	value []byte,
	ifRevision *uint64,
) (
	revision uint64,
	err error,
) {
	if err = s.faults.Trip(fault.CallStorageSet); err != nil {
		return 0, err
	}
	s.settleRace(key)
	if err = s.guard(key, ifRevision); err != nil {
		return 0, err
	}
	return s.put(key, value), nil
}

func (s *Storage) Delete(
	key string,
	ifRevision *uint64,
) error {
	if err := s.faults.Trip(fault.CallStorageDelete); err != nil {
		return err
	}
	s.settleRace(key)
	if err := s.guard(key, ifRevision); err != nil {
		return err
	}
	delete(s.entries, key)
	return nil
}

func (s *Storage) Batch(ops []Op) error {
	if err := s.faults.Trip(fault.CallStorageBatch); err != nil {
		return err
	}
	for _, op := range ops {
		s.settleRace(op.Key)
	}
	for _, op := range ops {
		if err := s.guard(op.Key, op.IfRevision); err != nil {
			return err
		}
	}
	for _, op := range ops {
		s.apply(op)
	}
	return nil
}

func (s *Storage) List(prefix string) (
	keys []string,
	err error,
) {
	if err = s.faults.Trip(fault.CallStorageList); err != nil {
		return nil, err
	}
	return keysWithPrefix(s.entries, prefix), nil
}

func (s *Storage) BlobPut(
	key string,
	data []byte,
) error {
	if err := s.faults.Trip(fault.CallStorageBlobPut); err != nil {
		return err
	}
	s.blobs[key] = slices.Clone(data)
	return nil
}

func (s *Storage) BlobGet(key string) (
	data []byte,
	found bool,
	err error,
) {
	if err = s.faults.Trip(fault.CallStorageBlobGet); err != nil {
		return nil, false, err
	}
	data, found = s.blobs[key]
	return slices.Clone(data), found, nil
}

func (s *Storage) BlobDelete(key string) error {
	if err := s.faults.Trip(fault.CallStorageBlobDelete); err != nil {
		return err
	}
	delete(s.blobs, key)
	return nil
}

func (s *Storage) BlobList(prefix string) (
	keys []string,
	err error,
) {
	if err = s.faults.Trip(fault.CallStorageBlobList); err != nil {
		return nil, err
	}
	return keysWithPrefix(s.blobs, prefix), nil
}

func (s *Storage) settleRace(key string) {
	value, armed := s.racing[key]
	if !armed {
		return
	}
	delete(s.racing, key)
	s.put(key, value)
}

func (s *Storage) guard(
	key string,
	ifRevision *uint64,
) error {
	current := s.entries[key].Revision
	if ifRevision != nil && *ifRevision != current {
		return fault.Conflict(current)
	}
	return nil
}

func (s *Storage) apply(op Op) {
	if op.Removes {
		delete(s.entries, op.Key)
		return
	}
	s.put(op.Key, op.Value)
}

func (s *Storage) put(
	key string,
	value []byte,
) (revision uint64) {
	revision = s.entries[key].Revision + 1
	s.entries[key] = Entry{Value: slices.Clone(value), Revision: revision}
	return revision
}

func keysWithPrefix[V any](
	source map[string]V,
	prefix string,
) []string {
	matching := slices.DeleteFunc(slices.Collect(maps.Keys(source)), func(key string) bool {
		return !strings.HasPrefix(key, prefix)
	})
	slices.Sort(matching)
	return matching
}

func tstorageEncodeFault(err error) types.Error {
	var failure fault.Error
	if !errors.As(err, &failure) {
		return types.ErrorFailed(err.Error())
	}
	switch failure.Kind {
	case fault.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(failure.Message))
	case fault.KindDeniedNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(failure.Message))
	case fault.KindUnavailable:
		return types.ErrorUnavailable(failure.Message)
	case fault.KindInvalid:
		return types.ErrorInvalid(failure.Message)
	case fault.KindNotFound:
		return types.ErrorNotFound(failure.Message)
	case fault.KindConflict:
		return types.ErrorConflict(failure.Revision)
	case fault.KindTimeout:
		return types.ErrorTimeout()
	case fault.KindCancelled:
		return types.ErrorCancelled()
	case fault.KindFull:
		return types.ErrorFull()
	case fault.KindFailed:
		return types.ErrorFailed(failure.Message)
	}
	return types.ErrorFailed(failure.Message)
}

func Table(store *Storage) kv.Imports {
	return kv.Imports{
		Get: func(key string) cm.Result[witstorage.OptionEntryShape, cm.Option[witstorage.Entry], witstorage.Error] {
			entry, found, err := store.Get(key)
			if err != nil {
				return cm.Err[cm.Result[witstorage.OptionEntryShape, cm.Option[witstorage.Entry], witstorage.Error]](tstorageEncodeFault(err))
			}
			if !found {
				return cm.OK[cm.Result[witstorage.OptionEntryShape, cm.Option[witstorage.Entry], witstorage.Error]](cm.None[witstorage.Entry]())
			}
			return cm.OK[cm.Result[witstorage.OptionEntryShape, cm.Option[witstorage.Entry], witstorage.Error]](
				cm.Some(witstorage.Entry{Value: cm.ToList(entry.Value), Revision: entry.Revision}),
			)
		},
		Set: func(
			key string,
			value cm.List[uint8],
			ifRevision cm.Option[uint64],
		) cm.Result[witstorage.ErrorShape, uint64, witstorage.Error] {
			revision, err := store.Set(key, value.Slice(), ifRevision.Some())
			if err != nil {
				return cm.Err[cm.Result[witstorage.ErrorShape, uint64, witstorage.Error]](tstorageEncodeFault(err))
			}
			return cm.OK[cm.Result[witstorage.ErrorShape, uint64, witstorage.Error]](revision)
		},
		Delete: func(
			key string,
			ifRevision cm.Option[uint64],
		) cm.Result[witstorage.Error, struct{}, witstorage.Error] {
			if err := store.Delete(key, ifRevision.Some()); err != nil {
				return cm.Err[cm.Result[witstorage.Error, struct{}, witstorage.Error]](tstorageEncodeFault(err))
			}
			return cm.OK[cm.Result[witstorage.Error, struct{}, witstorage.Error]](struct{}{})
		},
		List: func(prefix string) cm.Result[witstorage.ErrorShape, cm.List[string], witstorage.Error] {
			keys, err := store.List(prefix)
			if err != nil {
				return cm.Err[cm.Result[witstorage.ErrorShape, cm.List[string], witstorage.Error]](tstorageEncodeFault(err))
			}
			return cm.OK[cm.Result[witstorage.ErrorShape, cm.List[string], witstorage.Error]](cm.ToList(keys))
		},
	}
}
