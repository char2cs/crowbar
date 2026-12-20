package broker

import (
	"context"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"log/slog"
	"net/http"

	"github.com/char2cs/crowbar/api/internal/core/binpath"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/fs"
	brokernet "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/net"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/orphan"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/process"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/secret"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/fetch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/tree"
)

type Broker interface {
	Run(ctx context.Context, spec launch.Spec) (proc Process, err error)
	Drain(ctx context.Context, scope launch.StopScope)
	Sweep(ctx context.Context) (err error)
	Read(scope tree.Scope, path string, offset int64, length int64) (data []byte, err error)
	Write(scope tree.Scope, path string, data []byte) (err error)
	List(scope tree.Scope, path string) (entries []tree.Entry, err error)
	Stat(scope tree.Scope, path string) (entry tree.Entry, err error)
	Remove(scope tree.Scope, path string, depth tree.Depth) (err error)
	Rename(scope tree.Scope, from string, to string) (err error)
	Mkdir(scope tree.Scope, path string) (err error)
	Fetch(ctx context.Context, req fetch.Request) (res fetch.Response, err error)
	SecretGet(extension string, name string) (value string, found bool, err error)
	SecretSet(extension string, name string, value string) (err error)
	SecretDelete(extension string, name string) (err error)
	Purge(ctx context.Context, id extension.ID) error
}

func New(
	env []string,
	limits launch.Limits,
	clock clock.Clock,
	runDir string,
	home string,
	client *http.Client,
	backend secret.Backend,
	log *slog.Logger,
) (
	broker Broker,
	err error,
) {
	runner, err := process.New(binpath.NewResolver(), env, limits, clock, runDir, log)
	if err != nil {
		return nil, err
	}
	sweeper, err := orphan.NewSweeper(runDir, limits.Grace, log)
	if err != nil {
		return nil, err
	}
	files, err := fs.New(home)
	if err != nil {
		return nil, err
	}
	return &hub{
		runner:  runner,
		sweeper: sweeper,
		files:   files,
		fetcher: brokernet.New(client, log),
		vault:   secret.New(backend),
	}, nil
}
