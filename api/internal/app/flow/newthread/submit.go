package newthread

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

const noValues = "{}"

type Submit struct {
	extensions SubmitExtensions
	puller     SubmitPuller
	placer     SubmitPlacer
	intents    SubmitIntents
	progress   SubmitProgress
	threads    SubmitThreads
}

func NewSubmit(
	extensions SubmitExtensions,
	puller SubmitPuller,
	placer SubmitPlacer,
	intents SubmitIntents,
	progress SubmitProgress,
	threads SubmitThreads,
) *Submit {
	return &Submit{
		extensions: extensions,
		puller:     puller,
		placer:     placer,
		intents:    intents,
		progress:   progress,
		threads:    threads,
	}
}

func (s *Submit) Run(
	ctx context.Context,
	in SubmitInput,
) (
	outcome SubmitOutcome,
	err error,
) {
	outcome, err = s.drive(ctx, in)
	if err == nil {
		return outcome, nil
	}
	_, failure := s.threads.Fail(ctx, in.Request.ID, problem.Of(err).Message)
	if failure != nil {
		return outcome, errors.Join(err, fmt.Errorf("newthread: submit %s: fail thread: %w", in.Request.ID, failure))
	}
	return outcome, err
}

func (s *Submit) drive(
	ctx context.Context,
	in SubmitInput,
) (
	outcome SubmitOutcome,
	err error,
) {
	req := in.Request
	req.Footer = slices.Clone(req.Footer)
	folder := req.Folder
	if in.Owner != "" {
		folder, req, err = s.owner(ctx, in, req)
		if err != nil {
			return SubmitOutcome{}, err
		}
	}
	for _, ext := range othersOf(in, req) {
		_, req, err = s.submit(ctx, in, req, ext)
		if err != nil {
			return SubmitOutcome{}, err
		}
	}
	return SubmitOutcome{Footer: req.Footer, Folder: folder}, nil
}

func (s *Submit) owner(
	ctx context.Context,
	in SubmitInput,
	req CreateRequest,
) (
	folder string,
	next CreateRequest,
	err error,
) {
	result, next, err := s.submit(ctx, in, req, in.Owner)
	if err != nil {
		return "", next, err
	}
	folder, err = s.placer.Resolve(ctx, PlaceInput{
		Space:    req.Space,
		Thread:   req.ID,
		Owner:    in.Owner,
		Returned: result.Folder,
	})
	if err != nil {
		return "", next, fmt.Errorf("newthread: submit %s: place: %w", req.ID, err)
	}
	return folder, next, nil
}

func (s *Submit) submit(
	ctx context.Context,
	in SubmitInput,
	req CreateRequest,
	ext extension.ID,
) (
	result SubmitResult,
	next CreateRequest,
	err error,
) {
	entry, next, err := s.answer(ctx, in, req, ext)
	if err != nil {
		return SubmitResult{}, next, err
	}
	result, err = s.extensions.Submit(ctx, submitCall(in, next, entry))
	if err != nil {
		return SubmitResult{}, next, fmt.Errorf("newthread: submit %s of %s: %w", entry.Submit, ext, err)
	}
	item := domainoperation.Item{ID: itemID(entry), Label: entry.Submit, State: domainoperation.Succeeded}
	if _, err := s.progress.Progress(ctx, req.ID, item); err != nil {
		return SubmitResult{}, next, fmt.Errorf("newthread: submit %s of %s: record: %w", entry.Submit, ext, err)
	}
	return result, next, nil
}

func (s *Submit) answer(
	ctx context.Context,
	in SubmitInput,
	req CreateRequest,
	ext extension.ID,
) (
	entry CreateFooter,
	next CreateRequest,
	err error,
) {
	at := slices.IndexFunc(req.Footer, func(held CreateFooter) bool { return held.Ext == ext })
	if at >= 0 {
		return req.Footer[at], req, nil
	}
	entry, err = s.puller.Entry(ctx, PullInput{Ext: ext, Space: req.Space, Folder: req.Folder, OwnerKey: ownerKeyOf(in, ext)})
	if err != nil {
		return CreateFooter{}, req, fmt.Errorf("newthread: submit %s: %w", req.ID, err)
	}
	next = req
	next.Footer = append(slices.Clone(req.Footer), entry)
	if err := s.store(ctx, next); err != nil {
		return CreateFooter{}, next, err
	}
	return entry, next, nil
}

func (s *Submit) store(
	ctx context.Context,
	req CreateRequest,
) error {
	intent, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("newthread: submit %s: intent: %w", req.ID, err)
	}
	action := &call.Action{ID: domainoperation.ThreadCreate.String(), Target: req.ID, Values: intent}
	if err := s.intents.Store(ctx, req.ID, fact.Intent{Origin: event.UserOrigin(), Action: action}); err != nil {
		return fmt.Errorf("newthread: submit %s: store intent: %w", req.ID, err)
	}
	return nil
}

func othersOf(
	in SubmitInput,
	req CreateRequest,
) (
	others []extension.ID,
) {
	for _, ext := range in.Declared {
		others = appendOther(others, ext, in.Owner)
	}
	for _, entry := range req.Footer {
		others = appendOther(others, entry.Ext, in.Owner)
	}
	return others
}

func appendOther(
	others []extension.ID,
	ext extension.ID,
	owner extension.ID,
) []extension.ID {
	if ext == owner || slices.Contains(others, ext) {
		return others
	}
	return append(others, ext)
}

func submitCall(
	in SubmitInput,
	req CreateRequest,
	entry CreateFooter,
) SubmitCall {
	values := entry.Values
	if len(values) == 0 {
		values = json.RawMessage(noValues)
	}
	return SubmitCall{
		Ext:       entry.Ext,
		Submit:    entry.Submit,
		Values:    values,
		Space:     req.Space,
		Folder:    req.Folder,
		OwnerKey:  ownerKeyOf(in, entry.Ext),
		Thread:    domainthread.ID(req.ID),
		Key:       idempotency.AttemptKey(req.ID, in.Attempt),
		Operation: req.ID,
	}
}

func ownerKeyOf(
	in SubmitInput,
	ext extension.ID,
) string {
	if ext == in.Owner {
		return in.OwnerKey
	}
	return ""
}

func itemID(
	entry CreateFooter,
) string {
	return entry.Ext.String() + "/" + entry.Submit
}
