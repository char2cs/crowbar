package announce

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/courier"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

const (
	holdingFailure = "extension: spaces of %s: %w"
	payloadFailure = "extension: started payload of space %s: %w"
)

type pendingStarts struct {
	identifiers port.Identifiers
	holders     []Holder
	mu          sync.Mutex
	pending     map[extension.ID]map[string]courier.Errand
}

func (s *pendingStarts) Announce(
	ctx context.Context,
	id extension.ID,
) error {
	spaces, held := s.spaces(ctx, id)
	s.mu.Lock()
	defer s.mu.Unlock()
	pending := map[string]courier.Errand{}
	if held != nil {
		maps.Copy(pending, s.pending[id])
	}
	var failures []error
	for _, spaceID := range spaces {
		errand, err := s.errand(id, spaceID)
		pending[spaceID] = errand
		failures = append(failures, err)
	}
	s.pending[id] = pending
	return errors.Join(held, errors.Join(failures...))
}

func (s *pendingStarts) spaces(
	ctx context.Context,
	id extension.ID,
) (
	spaces []string,
	err error,
) {
	var failures []error
	for _, holder := range s.holders {
		held, err := holder.Spaces(ctx, id)
		spaces = append(spaces, held...)
		failures = append(failures, err)
	}
	slices.Sort(spaces)
	if err = errors.Join(failures...); err != nil {
		err = fmt.Errorf(holdingFailure, id, err)
	}
	return slices.Compact(spaces), err
}

func (s *pendingStarts) errand(
	id extension.ID,
	spaceID string,
) (
	errand courier.Errand,
	err error,
) {
	if waiting, found := s.pending[id][spaceID]; found {
		return waiting, nil
	}
	payload, err := json.Marshal(map[string]string{"space-id": spaceID})
	if err != nil {
		return errand, fmt.Errorf(payloadFailure, spaceID, err)
	}
	return courier.Errand{
		Extension: id,
		Event:     event.CrowbarStarted.String(),
		SpaceID:   spaceID,
		Payload:   string(payload),
		Receipt:   s.identifiers.New(),
		From:      s,
	}, nil
}

func (s *pendingStarts) Undelivered(
	_ context.Context,
	id extension.ID,
) (
	errands []courier.Errand,
	err error,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, spaceID := range slices.Sorted(maps.Keys(s.pending[id])) {
		errands = append(errands, s.pending[id][spaceID])
	}
	return errands, nil
}

func (s *pendingStarts) Delivered(
	_ context.Context,
	errand courier.Errand,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pending[errand.Extension][errand.SpaceID].Receipt == errand.Receipt {
		delete(s.pending[errand.Extension], errand.SpaceID)
	}
	return nil
}
