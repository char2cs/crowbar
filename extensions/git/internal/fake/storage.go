package fake

import (
	"maps"
	"slices"
	"strings"
)

type Storage struct {
	faults  *Faults
	entries map[string]StorageEntry
	blobs   map[string][]byte
	racing  map[string][]byte
}

func NewStorage(faults *Faults) *Storage {
	return &Storage{
		faults:  faults,
		entries: map[string]StorageEntry{},
		blobs:   map[string][]byte{},
		racing:  map[string][]byte{},
	}
}

func SetOp(
	key string,
	value []byte,
	ifRevision *uint64,
) StorageOp {
	return StorageOp{Key: key, Value: value, IfRevision: ifRevision}
}

func DeleteOp(
	key string,
	ifRevision *uint64,
) StorageOp {
	return StorageOp{Key: key, IfRevision: ifRevision, Removes: true}
}

func (s *Storage) RaceWrite(
	key string,
	value []byte,
) {
	s.racing[key] = slices.Clone(value)
}

func (s *Storage) Get(key string) (
	entry StorageEntry,
	found bool,
	err error,
) {
	if err = s.faults.Trip(CallStorageGet); err != nil {
		return StorageEntry{}, false, err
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
	if err = s.faults.Trip(CallStorageSet); err != nil {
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
	if err := s.faults.Trip(CallStorageDelete); err != nil {
		return err
	}
	s.settleRace(key)
	if err := s.guard(key, ifRevision); err != nil {
		return err
	}
	delete(s.entries, key)
	return nil
}

func (s *Storage) Batch(ops []StorageOp) error {
	if err := s.faults.Trip(CallStorageBatch); err != nil {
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
	if err = s.faults.Trip(CallStorageList); err != nil {
		return nil, err
	}
	return keysWithPrefix(s.entries, prefix), nil
}

func (s *Storage) BlobPut(
	key string,
	data []byte,
) error {
	if err := s.faults.Trip(CallStorageBlobPut); err != nil {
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
	if err = s.faults.Trip(CallStorageBlobGet); err != nil {
		return nil, false, err
	}
	data, found = s.blobs[key]
	return slices.Clone(data), found, nil
}

func (s *Storage) BlobDelete(key string) error {
	if err := s.faults.Trip(CallStorageBlobDelete); err != nil {
		return err
	}
	delete(s.blobs, key)
	return nil
}

func (s *Storage) BlobList(prefix string) (
	keys []string,
	err error,
) {
	if err = s.faults.Trip(CallStorageBlobList); err != nil {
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
		return Conflict(current)
	}
	return nil
}

func (s *Storage) apply(op StorageOp) {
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
	s.entries[key] = StorageEntry{Value: slices.Clone(value), Revision: revision}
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
