package transport

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

const (
	unreachableReason = "the Crowbar daemon accepted the connection but did not answer within %s"
	dialOperation     = "dial"
)

type Transport struct {
	socket  string
	timeout time.Duration
}

func New(
	socket string,
	timeout time.Duration,
) Transport {
	return Transport{socket: socket, timeout: timeout}
}

var (
	ErrNotRunning  = errors.New("crowbar daemon is not running")
	ErrUnreachable = errors.New("crowbar daemon unreachable")
)

func (t Transport) send(
	ctx context.Context,
	method string,
	path string,
	body any,
) (
	raw []byte,
	err error,
) {
	payload, err := encodeBody(body)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, method, "http://unix"+path, payload)
	if err != nil {
		return nil, fmt.Errorf("ext: request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := t.client().Do(request)
	if err != nil {
		return nil, t.classify(err)
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	raw, err = io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("ext: read response: %w", err)
	}
	return raw, nil
}

func (t Transport) client() *http.Client {
	return &http.Client{
		Timeout: t.timeout,
		Transport: &http.Transport{
			DialContext: func(
				ctx context.Context,
				_ string,
				_ string,
			) (
				net.Conn,
				error,
			) {
				return (&net.Dialer{}).DialContext(ctx, "unix", t.socket)
			},
		},
	}
}

func (t Transport) classify(
	err error,
) error {
	var opErr *net.OpError
	if errors.As(err, &opErr) && opErr.Op == dialOperation {
		return ErrNotRunning
	}
	var timeout net.Error
	if errors.As(err, &timeout) && timeout.Timeout() {
		return fmt.Errorf("%w: "+unreachableReason, ErrUnreachable, t.timeout)
	}
	return fmt.Errorf("cannot reach the crowbar daemon: %w", err)
}

func IsNotRunning(
	err error,
) bool {
	return errors.Is(err, ErrNotRunning)
}
