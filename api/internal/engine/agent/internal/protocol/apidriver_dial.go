package protocol

import "context"

type ApidriverDial func(ctx context.Context) (JSONRPCTransport, error)
