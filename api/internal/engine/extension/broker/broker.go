package broker

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/char2cs/crowbar/api/internal/core/binpath"
	"github.com/char2cs/crowbar/api/internal/domain"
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

type Broker struct {
	runner  process.Runner
	sweeper *orphan.Sweeper
	files   *fs.Files
	fetcher *brokernet.Fetcher
	vault   *secret.Keychain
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
	broker *Broker,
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
	return &Broker{
		runner:  runner,
		sweeper: sweeper,
		files:   files,
		fetcher: brokernet.New(client, log),
		vault:   secret.New(backend),
	}, nil
}

func (b *Broker) Run(
	ctx context.Context,
	spec launch.Spec,
) (
	proc *Process,
	err error,
) {
	return b.runner.Run(ctx, spec)
}

func (b *Broker) Drain(
	ctx context.Context,
	scope launch.StopScope,
) {
	b.runner.Drain(ctx, scope)
}

func (b *Broker) Sweep(
	ctx context.Context,
) (
	err error,
) {
	return b.sweeper.Sweep(ctx)
}

func (b *Broker) Read(
	scope tree.Scope,
	path string,
	offset int64,
	length int64,
) (
	data []byte,
	err error,
) {
	return b.files.Read(scope, path, offset, length)
}

func (b *Broker) Write(
	scope tree.Scope,
	path string,
	data []byte,
) (
	err error,
) {
	return b.files.Write(scope, path, data)
}

func (b *Broker) List(
	scope tree.Scope,
	path string,
) (
	entries []tree.Entry,
	err error,
) {
	return b.files.List(scope, path)
}

func (b *Broker) Stat(
	scope tree.Scope,
	path string,
) (
	entry tree.Entry,
	err error,
) {
	return b.files.Stat(scope, path)
}

func (b *Broker) Remove(
	scope tree.Scope,
	path string,
	depth tree.Depth,
) (
	err error,
) {
	return b.files.Remove(scope, path, depth)
}

func (b *Broker) Rename(
	scope tree.Scope,
	from string,
	to string,
) (
	err error,
) {
	return b.files.Rename(scope, from, to)
}

func (b *Broker) Mkdir(
	scope tree.Scope,
	path string,
) (
	err error,
) {
	return b.files.Mkdir(scope, path)
}

func (b *Broker) Fetch(
	ctx context.Context,
	req fetch.Request,
) (
	res fetch.Response,
	err error,
) {
	return b.fetcher.Fetch(ctx, req)
}

func (b *Broker) SecretGet(
	extension string,
	name string,
) (
	value string,
	found bool,
	err error,
) {
	return b.vault.Get(extension, name)
}

func (b *Broker) SecretSet(
	extension string,
	name string,
	value string,
) (
	err error,
) {
	return b.vault.Set(extension, name, value)
}

func (b *Broker) SecretDelete(
	extension string,
	name string,
) (
	err error,
) {
	return b.vault.Delete(extension, name)
}

func (b *Broker) Purge(
	ctx context.Context,
	id domain.ExtensionID,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := b.vault.Purge(id.String()); err != nil {
		return fmt.Errorf("broker: purge secrets of %s: %w", id, err)
	}
	return nil
}
