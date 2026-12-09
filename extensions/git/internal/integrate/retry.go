package integrate

import (
	"errors"
	"fmt"
)

func (s *Service) Retry(req RetryRequest) error {
	state, err := decodeRetryState(req.RetryState)
	if err != nil {
		return err
	}
	keys := state.Folders
	if len(keys) == 0 {
		keys = []string{req.Key}
	}
	all, err := s.tree(req.Space)
	if err != nil {
		return err
	}
	if err = s.restore(all, keys); err != nil {
		return err
	}
	for _, key := range keys {
		s.refresh(req.Space, key)
	}
	return s.ready(req.Space, keys)
}

func (s *Service) restore(
	all tree,
	keys []string,
) error {
	var failures []error
	for _, key := range keys {
		folder, found := all.find(key)
		if !found || folder.Path == "" {
			continue
		}
		if err := s.deps.Restorer.LeaveAsFound(folder.Path); err != nil {
			failures = append(failures, fmt.Errorf("integrate: restore %s: %w", key, err))
		}
	}
	return errors.Join(failures...)
}

func (s *Service) refresh(
	space string,
	key string,
) {
	if err := s.deps.Refresher.Refresh(space, key); err != nil {
		s.deps.Logger.Warn("integrate: refresh " + key + " (continuing): " + err.Error())
	}
}
