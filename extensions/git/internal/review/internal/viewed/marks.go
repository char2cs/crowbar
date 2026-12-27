package viewed

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/change"
	"github.com/char2cs/crowbar/extensions/git/internal/review/record"
)

const pageMarks = 5000

type Marks struct {
	records record.Store
}

func New(records record.Store) Marks {
	return Marks{records: records}
}

func (m Marks) Page(
	owner string,
	from string,
) (
	page Page,
	err error,
) {
	if err = m.settle(owner); err != nil {
		return Page{}, err
	}
	prefix := record.ViewedPrefix(owner)
	keys, err := m.records.Reader.List(prefix)
	if err != nil {
		return Page{}, fmt.Errorf("review: list %s: %w", prefix, err)
	}
	slices.Sort(keys)
	page = Page{Workspace: owner, Marks: map[string]string{}}
	for _, key := range keys {
		bucket := strings.TrimPrefix(key, prefix)
		if bucket < from {
			continue
		}
		if len(page.Marks) >= pageMarks {
			page.Next = &bucket
			return page, nil
		}
		if err = m.collect(key, page.Marks); err != nil {
			return Page{}, err
		}
	}
	return page, nil
}

func (m Marks) Mark(
	owner string,
	marks []change.ViewedMark,
) error {
	signatures := make(map[string]string, len(marks))
	for _, mark := range marks {
		signatures[mark.Path] = mark.Signature
	}
	if err := m.settle(owner); err != nil {
		return err
	}
	return m.apply(owner, signatures, put)
}

func (m Marks) Clear(
	owner string,
	paths []string,
) error {
	named := make(map[string]string, len(paths))
	for _, path := range paths {
		named[path] = ""
	}
	if err := m.settle(owner); err != nil {
		return err
	}
	return m.apply(owner, named, drop)
}

func (m Marks) apply(
	owner string,
	marks map[string]string,
	alter edit,
) error {
	for bucket, members := range grouped(marks) {
		if err := m.modify(owner, bucket, members, alter); err != nil {
			return err
		}
	}
	return nil
}

func (m Marks) modify(
	owner string,
	bucket string,
	marks map[string]string,
	alter edit,
) error {
	_, err := record.Modify(m.records, record.ViewedPrefix(owner)+bucket, func(
		current *map[string]string,
	) (
		next map[string]string,
		err error,
	) {
		next = map[string]string{}
		if current != nil {
			maps.Copy(next, *current)
		}
		alter(next, marks)
		return next, nil
	})
	return err
}

func (m Marks) collect(
	key string,
	into map[string]string,
) error {
	entry, found, err := m.records.Reader.Get(key)
	if err != nil {
		return fmt.Errorf("review: get %s: %w", key, err)
	}
	if !found {
		return nil
	}
	held, err := record.Decode[map[string]string](key, entry.Value)
	if err != nil {
		return err
	}
	maps.Copy(into, *held)
	return nil
}
