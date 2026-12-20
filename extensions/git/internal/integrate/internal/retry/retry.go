package retry

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/tree"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/lifecycle"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/retrystate"
)

func (s *repeater) Retry(req Request) error {
	keys, err := retrystate.Decode(req.RetryState)
	if err != nil {
		return err
	}
	if len(keys) == 0 {
		keys = []string{req.Key}
	}
	all, err := s.session.Tree(req.Space)
	if err != nil {
		return err
	}
	if err = s.restore(all, keys); err != nil {
		return err
	}
	for _, key := range keys {
		s.refresh(req.Space, key)
	}
	return s.session.Ready(req.Space, keys)
}

func (s *repeater) restore(
	all tree.Tree,
	keys []string,
) error {
	var failures []error
	for _, key := range keys {
		folder, found := all.Find(key)
		if !found || folder.Path == "" {
			continue
		}
		if err := s.session.Deps().Restorer.LeaveAsFound(folder.Path); err != nil {
			failures = append(failures, fmt.Errorf("integrate: restore %s: %w", key, err))
		}
	}
	return errors.Join(failures...)
}

func (s *repeater) refresh(
	space string,
	key string,
) {
	if err := s.session.Deps().Refresher.Refresh(space, key); err != nil {
		s.session.Deps().Logger.Warn("integrate: refresh " + key + " (continuing): " + err.Error())
	}
}

func New(session *lifecycle.Session) Retrier {
	return &repeater{session: session}
}
