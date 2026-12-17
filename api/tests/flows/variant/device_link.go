package variant

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
)

var ErrDeviceNoStream = errors.New("variant: the device listener link carries no event stream")

type deviceLink struct {
	paired *client.Paired
}

func deviceLinkTo(
	url string,
) (
	link Link,
	err error,
) {
	if url == "" {
		return nil, nil
	}
	endpoint, err := client.NewEndpoint(url)
	if err != nil {
		return nil, fmt.Errorf("device link: %w", err)
	}
	return deviceLink{paired: client.Local(endpoint)}, nil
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

func (d deviceLink) Reopen(
	context.Context,
) error {
	return nil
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
