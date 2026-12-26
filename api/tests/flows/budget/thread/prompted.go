package thread

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"
	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/session"
	"github.com/char2cs/crowbar/api/tests/flows/client"
)

const (
	threadPathFmt = "/v1/spaces/%s/threads/%s"
	promptsSuffix = "/prompts"
	rowsSuffix    = "/rows"
	rowsBefore    = "1000"
	rowsBytes     = "262144"
	replyKind     = "assistant_text"
	promptDetail  = "engine time; with the provider's start-up %s, start-up %s"
)

type prompted struct {
	engine  limit.Samples
	total   limit.Samples
	startup limit.Samples
}

func (p prompted) verdict(
	failure error,
) limit.Verdict {
	row := limit.PromptOverhead()
	verdict := limit.Timed(row, p.engine, failure)
	total, _ := p.total.Percentile(row.Percentile)
	startup, found := p.startup.Percentile(row.Percentile)
	if !found {
		return verdict
	}
	verdict.Detail = fmt.Sprintf(promptDetail, row.Format(int64(total)), row.Format(int64(startup)))
	return verdict
}

func (s scene) prompts(
	ctx context.Context,
) (
	measured prompted,
	err error,
) {
	id, first := uuid.NewString(), uuid.NewString()
	if _, err = s.spawn(ctx, id, first); err != nil {
		return prompted{}, fmt.Errorf("prompt overhead: %w", err)
	}
	if err = s.answered(ctx, id, first); err != nil {
		return prompted{}, fmt.Errorf("prompt overhead: %w", err)
	}
	for range actions {
		elapsed, startup, promptErr := s.prompt(ctx, id, uuid.NewString())
		if promptErr != nil {
			return measured, fmt.Errorf("prompt overhead: %w", promptErr)
		}
		measured.engine = append(measured.engine, elapsed-startup)
		measured.total = append(measured.total, elapsed)
		measured.startup = append(measured.startup, startup)
	}
	return measured, nil
}

func (s scene) prompt(
	ctx context.Context,
	id string,
	text string,
) (
	elapsed time.Duration,
	startup time.Duration,
	err error,
) {
	ctx, cancel := context.WithTimeout(ctx, stepTimeout)
	defer cancel()
	body, err := json.Marshal(map[string]string{"text": text, "clientRequestId": uuid.NewString()})
	if err != nil {
		return 0, 0, err
	}
	request := binding.Request{Method: http.MethodPost, Path: fmt.Sprintf(threadPathFmt, s.where.Space, id) + promptsSuffix, Body: body}
	start := time.Now()
	if _, err = s.open.Call(ctx, request); err != nil {
		return 0, 0, err
	}
	at, startup, err := s.awaitArrival(ctx, text)
	if err != nil {
		return 0, 0, err
	}
	return at.Sub(start), startup, s.answered(ctx, id, text)
}

func (s scene) awaitArrival(
	ctx context.Context,
	text string,
) (
	at time.Time,
	startup time.Duration,
	err error,
) {
	err = session.Until(ctx, "the prompt at the provider", func(
		context.Context,
	) (
		found bool,
		lookErr error,
	) {
		at, startup, found, lookErr = s.provider.Received(text)
		return found, lookErr
	})
	return at, startup, err
}

func (s scene) answered(
	ctx context.Context,
	id string,
	text string,
) error {
	ctx, cancel := context.WithTimeout(ctx, stepTimeout)
	defer cancel()
	path := fmt.Sprintf(threadPathFmt, s.where.Space, id)
	rows := binding.Request{Method: http.MethodGet, Path: path + rowsSuffix, Query: url.Values{"before": {rowsBefore}, "bytes": {rowsBytes}}}
	return session.Until(ctx, "the answer to "+text, func(
		ctx context.Context,
	) (
		bool,
		error,
	) {
		read, err := s.open.Call(ctx, rows)
		if err != nil {
			return false, err
		}
		echoed, err := echoes(read, text)
		if err != nil || !echoed {
			return false, err
		}
		return s.idle(ctx, path)
	})
}

func echoes(
	read client.Response,
	text string,
) (
	echoed bool,
	err error,
) {
	var page struct {
		Rows []struct {
			Kind string `json:"kind"`
			Body struct {
				Text string `json:"text"`
			} `json:"body"`
		} `json:"rows"`
	}
	if err = read.Data(&page); err != nil {
		return false, err
	}
	for _, row := range page.Rows {
		said := row.Kind == replyKind && strings.HasPrefix(row.Body.Text, session.EchoPrefix)
		if said && strings.Contains(row.Body.Text, text) {
			return true, nil
		}
	}
	return false, nil
}

func (s scene) idle(
	ctx context.Context,
	path string,
) (
	idle bool,
	err error,
) {
	read, err := s.open.Call(ctx, binding.Request{Method: http.MethodGet, Path: path})
	if err != nil {
		return false, err
	}
	var held struct {
		Working bool `json:"working"`
	}
	if err = read.Data(&held); err != nil {
		return false, err
	}
	return !held.Working, nil
}
