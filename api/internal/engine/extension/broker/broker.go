package broker

import (
	"log/slog"
	"net/http"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/core/binpath"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/fs"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/job"
	brokernet "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/net"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/orphan"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/process"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/secret"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
)

type Broker struct {
	Runner  process.Runner
	Sweeper orphan.Sweeper
	Reader  fs.Reader
	Writer  fs.Writer
	Remover fs.Remover
	Fetcher brokernet.Fetcher
	Secrets secret.Keychain
	Purger  secret.Purger

	Jobs      job.Worker
	Outputs   job.Shelf
	Leftovers orphan.Sweeper
}

func New(
	env []string,
	limits launch.Limits,
	timer clock.Source,
	runDir string,
	home string,
	transport *http.Transport,
	engine Engine,
	backend secret.Backend,
	log *slog.Logger,
) (
	broker Broker,
	err error,
) {
	runner, err := process.New(binpath.NewResolver(), env, limits, timer, runDir, log)
	if err != nil {
		return Broker{}, err
	}
	sweeper, err := orphan.NewSweeper(runDir, limits.Grace, log)
	if err != nil {
		return Broker{}, err
	}
	reader, writer, remover, err := fs.New(home)
	if err != nil {
		return Broker{}, err
	}
	secrets, purger := secret.New(backend, log)
	jobs, err := openJobs(env, timer, filepath.Dir(runDir), secrets, brokernet.NewStreamer(transport, engine, log), log)
	if err != nil {
		return Broker{}, err
	}
	return Broker{
		Runner:  runner,
		Sweeper: sweeper,
		Reader:  reader,
		Writer:  writer,
		Remover: remover,
		Fetcher: brokernet.New(transport, engine, timer, log),
		Secrets: secrets,
		Purger:  purger,

		Jobs:      jobs.worker,
		Outputs:   jobs.shelf,
		Leftovers: jobs.leftovers,
	}, nil
}
