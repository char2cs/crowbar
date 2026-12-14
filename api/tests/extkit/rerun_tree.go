package extkit

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"reflect"
	"time"
)

const (
	treePathFormat   = "/v1/spaces/%s/tree"
	threadPathFormat = "/v1/spaces/%s/threads/%s"
	busyKind         = "busy"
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

type rerunTree struct {
	Folders []rerunFolder    `json:"folders"`
	Threads []rerunPlacement `json:"threads"`
}

func (s *HarnessSession) tree(
	ctx context.Context,
	space string,
) (
	tree rerunTree,
	err error,
) {
	if err = s.client.Call(ctx, http.MethodGet, fmt.Sprintf(treePathFormat, space), nil, &tree); err != nil {
		return rerunTree{}, fmt.Errorf("tree %s: %w", space, err)
	}
	return tree, nil
}

func (s *HarnessSession) settled(
	ctx context.Context,
	space string,
) (
	tree rerunTree,
	err error,
) {
	tree, err = s.tree(ctx, space)
	if err != nil {
		return rerunTree{}, err
	}
	ticker := time.NewTicker(settleInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return rerunTree{}, fmt.Errorf("settle %s: %w", space, ctx.Err())
		case <-ticker.C:
		}
		next, readErr := s.tree(ctx, space)
		if readErr != nil {
			return rerunTree{}, readErr
		}
		if reflect.DeepEqual(next, tree) {
			return next, nil
		}
		tree = next
	}
}

func (s *HarnessSession) threadsOpen(
	ctx context.Context,
	space string,
	tree rerunTree,
) (
	err error,
) {
	for _, placement := range tree.Threads {
		path := fmt.Sprintf(threadPathFormat, space, placement.Thread)
		if callErr := s.client.Call(ctx, http.MethodGet, path, nil, nil); callErr != nil {
			err = errors.Join(err, fmt.Errorf("open thread %s: %w", placement.Thread, callErr))
		}
	}
	return err
}

func (t rerunTree) shape() (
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

func (t rerunTree) sameShape(
	clean map[string]int,
) error {
	return matchShape(t.shape(), clean)
}

func matchShape(
	got map[string]int,
	clean map[string]int,
) error {
	if !maps.Equal(got, clean) {
		return fmt.Errorf("shape %v, clean run %v: %w", got, clean, ErrChanged)
	}
	return nil
}

func (t rerunTree) faults() (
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

func (t rerunTree) lost(
	after rerunTree,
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

func (t rerunTree) firstOwned(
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

func (t rerunTree) reclaimed(
	after rerunTree,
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
