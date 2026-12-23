package submission

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/retrieval"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/submission/port"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainsubmit "github.com/char2cs/crowbar/api/internal/domain/extension/submit"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/problem"

	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type submit struct {
	extensions port.SubmitExtensions
	puller     port.SubmitPuller
	placer     port.SubmitPlacer
	intents    port.SubmitIntents
	progress   port.SubmitProgress
	threads    port.SubmitThreads
}

func New(
	extensions port.SubmitExtensions,
	puller port.SubmitPuller,
	placer port.SubmitPlacer,
	intents port.SubmitIntents,
	progress port.SubmitProgress,
	threads port.SubmitThreads,
) Submitter {
	return &submit{
		extensions: extensions,
		puller:     puller,
		placer:     placer,
		intents:    intents,
		progress:   progress,
		threads:    threads,
	}
}

func (s *submit) Run(
	ctx context.Context,
	in input.Submission,
) (
	outcome request.Outcome,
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

func (s *submit) drive(
	ctx context.Context,
	in input.Submission,
) (
	outcome request.Outcome,
	err error,
) {
	req := in.Request
	req.Footer = slices.Clone(req.Footer)
	folder := req.Folder
	if in.Owner != "" {
		folder, req, err = s.owner(ctx, in, req)
		if err != nil {
			return request.Outcome{}, err
		}
	}
	for _, ext := range request.Others(in.Declared, req.Footer, in.Owner) {
		req, err = s.contributor(ctx, in, req, ext)
		if err != nil {
			return request.Outcome{}, err
		}
	}
	return request.Outcome{Footer: req.Footer, Folder: folder}, nil
}

func (s *submit) contributor(
	ctx context.Context,
	in input.Submission,
	req request.Request,
	ext extension.ID,
) (
	next request.Request,
	err error,
) {
	_, next, err = s.submit(ctx, in, req, ext)
	if errors.Is(err, retrieval.ErrNoFooter) {
		return next, nil
	}
	return next, err
}

func (s *submit) owner(
	ctx context.Context,
	in input.Submission,
	req request.Request,
) (
	folder string,
	next request.Request,
	err error,
) {
	result, next, err := s.submit(ctx, in, req, in.Owner)
	if err != nil {
		return "", next, err
	}
	folder, err = s.placer.Resolve(ctx, input.Placement{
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

func (s *submit) submit(
	ctx context.Context,
	in input.Submission,
	req request.Request,
	ext extension.ID,
) (
	result domainsubmit.Result,
	next request.Request,
	err error,
) {
	entry, next, err := s.answer(ctx, in, req, ext)
	if err != nil {
		return domainsubmit.Result{}, next, err
	}
	result, err = s.extensions.Submit(ctx, submitCall(in, next, entry))
	if err != nil {
		return domainsubmit.Result{}, next, fmt.Errorf("newthread: submit %s of %s: %w", entry.Submit, ext, err)
	}
	item := domainoperation.Item{ID: request.ItemID(entry), Label: entry.Submit, State: domainoperation.Succeeded}
	if _, err := s.progress.Progress(ctx, req.ID, item); err != nil {
		return domainsubmit.Result{}, next, fmt.Errorf("newthread: submit %s of %s: record: %w", entry.Submit, ext, err)
	}
	return result, next, nil
}

func (s *submit) answer(
	ctx context.Context,
	in input.Submission,
	req request.Request,
	ext extension.ID,
) (
	entry request.Footer,
	next request.Request,
	err error,
) {
	at := slices.IndexFunc(req.Footer, func(held request.Footer) bool { return held.Ext == ext })
	if at >= 0 {
		return req.Footer[at], req, nil
	}
	entry, err = s.puller.Entry(ctx, input.Retrieval{Ext: ext, Space: req.Space, Folder: req.Folder, OwnerKey: ownerKeyOf(in, ext)})
	if err != nil {
		return request.Footer{}, req, fmt.Errorf("newthread: submit %s: %w", req.ID, err)
	}
	next = req
	next.Footer = append(slices.Clone(req.Footer), entry)
	if err := s.store(ctx, next); err != nil {
		return request.Footer{}, next, err
	}
	return entry, next, nil
}

func (s *submit) store(
	ctx context.Context,
	req request.Request,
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

func submitCall(
	in input.Submission,
	req request.Request,
	entry request.Footer,
) domainsubmit.Call {
	values := entry.Values
	if len(values) == 0 {
		values = json.RawMessage(request.NoValues)
	}
	return domainsubmit.Call{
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
	in input.Submission,
	ext extension.ID,
) string {
	if ext == in.Owner {
		return in.OwnerKey
	}
	return ""
}
