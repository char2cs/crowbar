package retry

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/lifecycle"
)

func (s *Retrier) Retry(req Request) error {
	state, err := lifecycle.DecodeRetryState(req.RetryState)
	if err != nil {
		return err
	}
	keys := state.Folders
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

func (s *Retrier) restore(
	all lifecycle.Tree,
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

func (s *Retrier) refresh(
	space string,
	key string,
) {
	if err := s.session.Deps().Refresher.Refresh(space, key); err != nil {
		s.session.Deps().Logger.Warn("integrate: refresh " + key + " (continuing): " + err.Error())
	}
}
