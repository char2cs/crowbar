package soak

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
)

func Reconnector(
	transport Transport,
	endpoint client.Endpoint,
	capture string,
) func(ctx context.Context) error {
	return func(ctx context.Context) (err error) {
		request, err := transport.Resolve(daemon.V1, "stream.open", nil)
		if err != nil {
			return fmt.Errorf("reconnect: %w", err)
		}
		paired := client.Local(endpoint)
		defer paired.Close()
		stream, err := client.OpenStream(ctx, paired, request, capture)
		if err != nil {
			return fmt.Errorf("reconnect: %w", err)
		}
		if err = stream.Close(); err != nil {
			return fmt.Errorf("reconnect: %w", err)
		}
		return nil
	}
}
