package interop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/tests/extkit/lifecycle"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/session/client"
	"github.com/char2cs/crowbar/api/tests/extkit/space"
	"github.com/char2cs/crowbar/api/tests/extkit/subject"
)

const (
	actionAvailable   = "consumer.available"
	actionPullRequest = "consumer.pull-request"
	actionLastEvent   = "consumer.last-event"
	actionChange      = "forge.change-pr"
	eventPRChanged    = "forge.pr-changed"
	pullRequestNumber = `"number":7`
	availableYes      = "true"
	availableNo       = "false"
	repoFormat        = `{"space-id":%q,"folder-id":%q}`
	folderLive        = "live"
	folderRestored    = "restored"
	unavailableWindow = time.Second
	deliveryWindow    = 5 * time.Second
	deliveryInterval  = 50 * time.Millisecond
)

var (
	ErrInteropAnswer  = errors.New("extkit: the consumer did not get the provider's answer")
	ErrNoDelivery     = errors.New("extkit: the consumer did not receive the provider's event")
	ErrNotUnavailable = errors.New("extkit: a call to a provider that is off did not fail at once as unavailable")
)

func Interop(
	ctx context.Context,
	s *session.Session,
	provider subject.Subject,
	consumer subject.Subject,
) (
	err error,
) {
	for _, subj := range []subject.Subject{provider, consumer} {
		if err = lifecycle.EnsureOn(ctx, s, subj); err != nil {
			return fmt.Errorf("interop: %w", err)
		}
	}
	spaceID, err := space.CreateSpace(ctx, s)
	if err != nil {
		return fmt.Errorf("interop: %w", err)
	}
	if err = interopLive(ctx, s, provider.ID, consumer.ID, spaceID, folderLive); err != nil {
		return fmt.Errorf("interop: provider on: %w", err)
	}
	if err = s.Disable(ctx, provider.ID); err != nil {
		return fmt.Errorf("interop: %w", err)
	}
	if err = interopOff(ctx, s, provider.ID, consumer.ID, spaceID); err != nil {
		return fmt.Errorf("interop: provider off: %w", err)
	}
	if err = s.Enable(ctx, provider.ID); err != nil {
		return fmt.Errorf("interop: %w", err)
	}
	if err = interopLive(ctx, s, provider.ID, consumer.ID, spaceID, folderRestored); err != nil {
		return fmt.Errorf("interop: provider on again: %w", err)
	}
	return nil
}

func interopAction(
	id string,
	spaceID string,
	folder string,
) session.Action {
	repo := json.RawMessage(fmt.Sprintf(repoFormat, spaceID, folder))
	return session.Action{ID: id, Values: repo, Origin: session.OriginUser, SpaceID: spaceID}
}

func interopLive(
	ctx context.Context,
	s *session.Session,
	provider string,
	consumer string,
	spaceID string,
	folder string,
) (
	err error,
) {
	if err = expectAvailable(ctx, s, consumer, spaceID, availableYes); err != nil {
		return err
	}
	answer, err := s.Act(ctx, consumer, interopAction(actionPullRequest, spaceID, folder))
	if err != nil {
		return err
	}
	if !strings.Contains(answer, pullRequestNumber) {
		return fmt.Errorf("answer %q: %w", answer, ErrInteropAnswer)
	}
	payload, err := s.Act(ctx, provider, interopAction(actionChange, spaceID, folder))
	if err != nil {
		return err
	}
	return awaitEvent(ctx, s, consumer, spaceID, payload)
}

func interopOff(
	ctx context.Context,
	s *session.Session,
	provider string,
	consumer string,
	spaceID string,
) (
	err error,
) {
	if err = expectAvailable(ctx, s, consumer, spaceID, availableNo); err != nil {
		return err
	}
	started := time.Now()
	_, err = s.Act(ctx, consumer, interopAction(actionPullRequest, spaceID, folderLive))
	var refused *client.CallError
	named := errors.As(err, &refused) && strings.Contains(refused.Message, provider)
	if !named || time.Since(started) > unavailableWindow {
		return errors.Join(ErrNotUnavailable, err)
	}
	return nil
}

func expectAvailable(
	ctx context.Context,
	s *session.Session,
	consumer string,
	spaceID string,
	want string,
) error {
	got, err := s.Act(ctx, consumer, interopAction(actionAvailable, spaceID, folderLive))
	if err != nil {
		return err
	}
	if got != want {
		return fmt.Errorf("available %q, want %q: %w", got, want, ErrInteropAnswer)
	}
	return nil
}

func awaitEvent(
	ctx context.Context,
	s *session.Session,
	consumer string,
	spaceID string,
	payload string,
) error {
	window, cancel := context.WithTimeout(ctx, deliveryWindow)
	defer cancel()
	ticker := time.NewTicker(deliveryInterval)
	defer ticker.Stop()
	for {
		recorded, err := s.Act(window, consumer, interopAction(actionLastEvent, spaceID, folderLive))
		if err != nil && window.Err() == nil {
			return err
		}
		if err == nil && recordsEvent(recorded, payload) {
			return nil
		}
		select {
		case <-window.Done():
			return fmt.Errorf("%s: %w", eventPRChanged, ErrNoDelivery)
		case <-ticker.C:
		}
	}
}

func recordsEvent(
	recorded string,
	payload string,
) bool {
	var record struct {
		Name    string          `json:"name"`
		Payload json.RawMessage `json:"payload"`
	}
	if json.Unmarshal([]byte(recorded), &record) != nil || record.Name != eventPRChanged {
		return false
	}
	var got, want any
	gotErr := json.Unmarshal(record.Payload, &got)
	wantErr := json.Unmarshal([]byte(payload), &want)
	return gotErr == nil && wantErr == nil && reflect.DeepEqual(got, want)
}
