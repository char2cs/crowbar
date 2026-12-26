package peer

import "context"

type Spawner func(ctx context.Context, server Server) (Peer, error)
