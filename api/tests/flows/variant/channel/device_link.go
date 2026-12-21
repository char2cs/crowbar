package channel

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/variant/endpoint"
)

var ErrDeviceNoStream = errors.New("variant: the device listener link carries no event stream")

type deviceLink struct {
	paired *client.Paired
}

func DeviceLinkTo(
	url string,
	certFile string,
) (
	link endpoint.Link,
	err error,
) {
	if url == "" {
		return nil, nil
	}
	target, err := client.NewEndpoint(url)
	if err != nil {
		return nil, fmt.Errorf("device link: %w", err)
	}
	return deviceLink{paired: client.Local(target.Pinned(certFile))}, nil
}

func (d deviceLink) Do(
	ctx context.Context,
	request binding.Request,
) (
	client.Response,
	error,
) {
	return d.paired.Do(ctx, request)
}

func (d deviceLink) ReadUntil(
	context.Context,
	string,
	time.Time,
) (
	client.Frame,
	error,
) {
	return client.Frame{}, ErrDeviceNoStream
}

func (d deviceLink) Read(
	context.Context,
	time.Time,
) (
	client.Frame,
	error,
) {
	return client.Frame{}, ErrDeviceNoStream
}
