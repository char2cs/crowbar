package job

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/job/internal/keep"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/job/internal/program"
	brokernet "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/net"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/fetch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/work"
)

func (c *crew) web(
	ctx context.Context,
	order work.Order,
	values []string,
	streams program.Streams,
) (
	result work.Result,
) {
	request, err := requestOf(*order.Web, values)
	if err != nil {
		return failed(err)
	}
	ctx, stop := c.limited(ctx, order)
	defer stop()
	streams.Started()
	status, err := c.streamer.Stream(ctx, request, streams.Output)
	return answered(ctx, order, status, err)
}

func requestOf(
	web work.Web,
	values []string,
) (
	request fetch.Request,
	err error,
) {
	header := web.Header.Clone()
	if header == nil {
		header = http.Header{}
	}
	for index, each := range web.Secrets {
		name := http.CanonicalHeaderKey(each.Target)
		unsafe := name == "" || brokernet.NeverCarriesKey(name)
		if unsafe {
			return fetch.Request{}, fault.Invalid{Reason: fmt.Sprintf("a secret can't go in the header %q", name)}
		}
		header.Set(name, values[index])
	}
	if len(web.Secrets) > 0 {
		header.Del("Accept-Encoding")
	}
	return fetch.Request{Method: web.Method, URL: web.URL, Header: header, Body: web.Body, Hosts: web.Hosts}, nil
}

func answered(
	ctx context.Context,
	order work.Order,
	status int,
	err error,
) (
	result work.Result,
) {
	switch {
	case errors.Is(err, keep.ErrFull):
		return failed(tooMuch())
	case err != nil && errors.Is(context.Cause(ctx), context.DeadlineExceeded):
		return timedOut(order.Limit)
	case err != nil && ctx.Err() != nil:
		return cancelled()
	case err != nil:
		return failed(err)
	case status < http.StatusOK || status >= http.StatusMultipleChoices:
		said := fmt.Sprintf("the answer was %d %s", status, http.StatusText(status))
		return work.Result{Outcome: work.Failed, Code: &status, Reason: said}
	default:
		return work.Result{Outcome: work.Done, Code: &status}
	}
}
