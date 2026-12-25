package tree

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"reflect"
	"time"

	"github.com/char2cs/crowbar/api/tests/extkit/session"
)

const (
	treePathFormat   = "/v1/spaces/%s/tree"
	threadPathFormat = "/v1/spaces/%s/threads/%s"
	busyKind         = "busy"
	pendingState     = "pending"
	threadsKey       = "threads"
	foldersKeyPrefix = "folders:"
	settleInterval   = 100 * time.Millisecond
)

var (
	ErrLost      = errors.New("extkit: a thread or a folder holding threads was lost")
	ErrDuplicate = errors.New("extkit: a thread or folder is duplicated")
	ErrBusy      = errors.New("extkit: a folder is left busy")
	ErrChanged   = errors.New("extkit: the tree differs from the clean run")

	ErrNotReclaimed = errors.New("extkit: a folder holding threads was not drawn again")
)

type Tree struct {
	Folders []rerunFolder    `json:"folders"`
	Threads []rerunPlacement `json:"threads"`
}

func Read(
	ctx context.Context,
	s *session.Session,
	spaceID string,
) (
	layout Tree,
	err error,
) {
	if err = s.Client().Call(ctx, http.MethodGet, fmt.Sprintf(treePathFormat, spaceID), nil, &layout); err != nil {
		return Tree{}, fmt.Errorf("tree %s: %w", spaceID, err)
	}
	return layout, nil
}

func Settled(
	ctx context.Context,
	s *session.Session,
	spaceID string,
) (
	layout Tree,
	err error,
) {
	layout, err = Read(ctx, s, spaceID)
	if err != nil {
		return Tree{}, err
	}
	ticker := time.NewTicker(settleInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return Tree{}, fmt.Errorf("settle %s: %w", spaceID, ctx.Err())
		case <-ticker.C:
		}
		next, readErr := Read(ctx, s, spaceID)
		if readErr != nil {
			return Tree{}, readErr
		}
		if reflect.DeepEqual(next, layout) {
			return next, nil
		}
		layout = next
	}
}

func ThreadPlaced(
	ctx context.Context,
	s *session.Session,
	spaceID string,
	thread string,
) error {
	path := fmt.Sprintf(threadPathFormat, spaceID, thread)
	ticker := time.NewTicker(settleInterval)
	defer ticker.Stop()
	for {
		var held struct {
			State string `json:"state"`
		}
		if err := s.Client().Call(ctx, http.MethodGet, path, nil, &held); err != nil {
			return fmt.Errorf("thread %s placed: %w", thread, err)
		}
		if held.State != pendingState {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("thread %s placed: %w", thread, ctx.Err())
		case <-ticker.C:
		}
	}
}

func ThreadsOpen(
	ctx context.Context,
	s *session.Session,
	spaceID string,
	layout Tree,
) (
	err error,
) {
	for _, placement := range layout.Threads {
		path := fmt.Sprintf(threadPathFormat, spaceID, placement.Thread)
		if callErr := s.Client().Call(ctx, http.MethodGet, path, nil, nil); callErr != nil {
			err = errors.Join(err, fmt.Errorf("open thread %s: %w", placement.Thread, callErr))
		}
	}
	return err
}

func (t Tree) Shape() (
	shape map[string]int,
) {
	shape = map[string]int{threadsKey: len(t.Threads)}
	for _, folder := range t.Folders {
		if !folder.Detached {
			shape[foldersKeyPrefix+folder.Owner]++
		}
	}
	return shape
}

func (t Tree) SameShape(
	clean map[string]int,
) error {
	return MatchShape(t.Shape(), clean)
}

func MatchShape(
	got map[string]int,
	clean map[string]int,
) error {
	if !maps.Equal(got, clean) {
		return fmt.Errorf("shape %v, clean run %v: %w", got, clean, ErrChanged)
	}
	return nil
}

func (t Tree) Faults() (
	err error,
) {
	folders := map[string]bool{}
	keys := map[string]struct{}{}
	for _, folder := range t.Folders {
		if folders[folder.ID] {
			err = errors.Join(err, fmt.Errorf("folder %s: %w", folder.ID, ErrDuplicate))
		}
		folders[folder.ID] = true
		err = errors.Join(err, folder.fault(keys))
	}
	threads := map[string]bool{}
	for _, placement := range t.Threads {
		if threads[placement.Thread] {
			err = errors.Join(err, fmt.Errorf("thread %s: %w", placement.Thread, ErrDuplicate))
		}
		threads[placement.Thread] = true
	}
	return err
}

func (f rerunFolder) fault(
	keys map[string]struct{},
) (
	err error,
) {
	if f.State.Kind == busyKind {
		err = fmt.Errorf("folder %s: %w", f.ID, ErrBusy)
	}
	if f.OwnerKey == "" || f.Detached {
		return err
	}
	identity := f.Owner + "/" + f.OwnerKey
	if _, taken := keys[identity]; taken {
		err = errors.Join(err, fmt.Errorf("folder %s key %s: %w", f.ID, identity, ErrDuplicate))
	}
	keys[identity] = struct{}{}
	return err
}

func (t Tree) Lost(
	after Tree,
) (
	err error,
) {
	present := map[string]bool{}
	for _, folder := range after.Folders {
		present[folder.ID] = true
	}
	for _, placement := range after.Threads {
		present[placement.Thread] = true
	}
	for _, placement := range t.Threads {
		if !present[placement.Thread] {
			err = errors.Join(err, fmt.Errorf("thread %s: %w", placement.Thread, ErrLost))
		}
		if placement.Folder != "" && !present[placement.Folder] {
			err = errors.Join(err, fmt.Errorf("folder %s: %w", placement.Folder, ErrLost))
		}
	}
	return err
}

func (t Tree) FirstOwned(
	owner string,
) (
	folder string,
	thread string,
) {
	for _, candidate := range t.Folders {
		if candidate.Owner == owner && !candidate.Detached {
			folder = candidate.ID
			break
		}
	}
	for _, placement := range t.Threads {
		if folder != "" && placement.Folder == folder {
			return folder, placement.Thread
		}
	}
	return folder, ""
}

func (t Tree) Reclaimed(
	after Tree,
) (
	err error,
) {
	attached := map[string]bool{}
	for _, folder := range after.Folders {
		attached[folder.ID] = !folder.Detached
	}
	for _, placement := range t.Threads {
		if placement.Folder != "" && !attached[placement.Folder] {
			err = errors.Join(err, fmt.Errorf("folder %s: %w", placement.Folder, ErrNotReclaimed))
		}
	}
	return err
}
