package extkit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"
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

func (s *HarnessSession) Interop(
	ctx context.Context,
	provider RerunSubject,
	consumer RerunSubject,
) (
	err error,
) {
	for _, subject := range []RerunSubject{provider, consumer} {
		if err = s.ensureOn(ctx, subject); err != nil {
			return fmt.Errorf("interop: %w", err)
		}
	}
	space, err := s.createSpace(ctx)
	if err != nil {
		return fmt.Errorf("interop: %w", err)
	}
	if err = s.interopLive(ctx, provider.ID, consumer.ID, space, folderLive); err != nil {
		return fmt.Errorf("interop: provider on: %w", err)
	}
	if err = s.Disable(ctx, provider.ID); err != nil {
		return fmt.Errorf("interop: %w", err)
	}
	if err = s.interopOff(ctx, provider.ID, consumer.ID, space); err != nil {
		return fmt.Errorf("interop: provider off: %w", err)
	}
	if err = s.Enable(ctx, provider.ID); err != nil {
		return fmt.Errorf("interop: %w", err)
	}
	if err = s.interopLive(ctx, provider.ID, consumer.ID, space, folderRestored); err != nil {
		return fmt.Errorf("interop: provider on again: %w", err)
	}
	return nil
}

func interopAction(
	id string,
	space string,
	folder string,
) HarnessAction {
	repo := json.RawMessage(fmt.Sprintf(repoFormat, space, folder))
	return HarnessAction{ID: id, Values: repo, Origin: OriginUser, SpaceID: space}
}

func (s *HarnessSession) interopLive(
	ctx context.Context,
	provider string,
	consumer string,
	space string,
	folder string,
) (
	err error,
) {
	if err = s.expectAvailable(ctx, consumer, space, availableYes); err != nil {
		return err
	}
	answer, err := s.Act(ctx, consumer, interopAction(actionPullRequest, space, folder))
	if err != nil {
		return err
	}
	if !strings.Contains(answer, pullRequestNumber) {
		return fmt.Errorf("answer %q: %w", answer, ErrInteropAnswer)
	}
	payload, err := s.Act(ctx, provider, interopAction(actionChange, space, folder))
	if err != nil {
		return err
	}
	return s.awaitEvent(ctx, consumer, space, payload)
}

func (s *HarnessSession) interopOff(
	ctx context.Context,
	provider string,
	consumer string,
	space string,
) (
	err error,
) {
	if err = s.expectAvailable(ctx, consumer, space, availableNo); err != nil {
		return err
	}
	started := time.Now()
	_, err = s.Act(ctx, consumer, interopAction(actionPullRequest, space, folderLive))
	var refused *HarnessCallError
	named := errors.As(err, &refused) && strings.Contains(refused.Message, provider)
	if !named || time.Since(started) > unavailableWindow {
		return errors.Join(ErrNotUnavailable, err)
	}
	return nil
}

func (s *HarnessSession) expectAvailable(
	ctx context.Context,
	consumer string,
	space string,
	want string,
) error {
	got, err := s.Act(ctx, consumer, interopAction(actionAvailable, space, folderLive))
	if err != nil {
		return err
	}
	if got != want {
		return fmt.Errorf("available %q, want %q: %w", got, want, ErrInteropAnswer)
	}
	return nil
}

func (s *HarnessSession) awaitEvent(
	ctx context.Context,
	consumer string,
	space string,
	payload string,
) error {
	window, cancel := context.WithTimeout(ctx, deliveryWindow)
	defer cancel()
	ticker := time.NewTicker(deliveryInterval)
	defer ticker.Stop()
	for {
		recorded, err := s.Act(window, consumer, interopAction(actionLastEvent, space, folderLive))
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
