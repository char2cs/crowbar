package broker

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/fs"
	brokernet "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/net"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/orphan"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/process"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/secret"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/fetch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/tree"
)

type hub struct {
	runner  process.Runner
	sweeper orphan.Sweeper
	files   fs.Files
	fetcher brokernet.Fetcher
	vault   secret.Keychain
}

func (b *hub) Run(
	ctx context.Context,
	spec launch.Spec,
) (
	proc Process,
	err error,
) {
	return b.runner.Run(ctx, spec)
}

func (b *hub) Drain(
	ctx context.Context,
	scope launch.StopScope,
) {
	b.runner.Drain(ctx, scope)
}

func (b *hub) Sweep(
	ctx context.Context,
) (
	err error,
) {
	return b.sweeper.Sweep(ctx)
}

func (b *hub) Read(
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

func (b *hub) Write(
	scope tree.Scope,
	path string,
	data []byte,
) (
	err error,
) {
	return b.files.Write(scope, path, data)
}

func (b *hub) List(
	scope tree.Scope,
	path string,
) (
	entries []tree.Entry,
	err error,
) {
	return b.files.List(scope, path)
}

func (b *hub) Stat(
	scope tree.Scope,
	path string,
) (
	entry tree.Entry,
	err error,
) {
	return b.files.Stat(scope, path)
}

func (b *hub) Remove(
	scope tree.Scope,
	path string,
	depth tree.Depth,
) (
	err error,
) {
	return b.files.Remove(scope, path, depth)
}

func (b *hub) Rename(
	scope tree.Scope,
	from string,
	to string,
) (
	err error,
) {
	return b.files.Rename(scope, from, to)
}

func (b *hub) Mkdir(
	scope tree.Scope,
	path string,
) (
	err error,
) {
	return b.files.Mkdir(scope, path)
}

func (b *hub) Fetch(
	ctx context.Context,
	req fetch.Request,
) (
	res fetch.Response,
	err error,
) {
	return b.fetcher.Fetch(ctx, req)
}

func (b *hub) SecretGet(
	extension string,
	name string,
) (
	value string,
	found bool,
	err error,
) {
	return b.vault.Get(extension, name)
}

func (b *hub) SecretSet(
	extension string,
	name string,
	value string,
) (
	err error,
) {
	return b.vault.Set(extension, name, value)
}

func (b *hub) SecretDelete(
	extension string,
	name string,
) (
	err error,
) {
	return b.vault.Delete(extension, name)
}

func (b *hub) Purge(
	ctx context.Context,
	id extension.ID,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := b.vault.Purge(id.String()); err != nil {
		return fmt.Errorf("broker: purge secrets of %s: %w", id, err)
	}
	return nil
}
