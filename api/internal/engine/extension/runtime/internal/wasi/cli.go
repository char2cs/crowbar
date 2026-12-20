package wasi

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/partite-ai/wacogo"
	"github.com/partite-ai/wacogo/host"
	"github.com/partite-ai/wacogo/wasi/cli/environment"
	"github.com/partite-ai/wacogo/wasi/cli/exit"
	"github.com/partite-ai/wacogo/wasi/cli/stderr"
	"github.com/partite-ai/wacogo/wasi/cli/stdin"
	"github.com/partite-ai/wacogo/wasi/cli/stdout"
	"github.com/partite-ai/wacogo/wasi/cli/terminalinput"
	"github.com/partite-ai/wacogo/wasi/cli/terminaloutput"
	"github.com/partite-ai/wacogo/wasi/cli/terminalstderr"
	"github.com/partite-ai/wacogo/wasi/cli/terminalstdin"
	"github.com/partite-ai/wacogo/wasi/cli/terminalstdout"
)

type cliProvider struct {
	order     []string
	instances map[string]*host.ComponentInstance
}

func newCliProvider(
	ctx context.Context,
	engine *wacogo.Engine,
	ioLink *ioProvider,
	logOut io.Writer,
	logErr io.Writer,
) (
	cli *cliProvider,
	err error,
) {
	cli = &cliProvider{instances: make(map[string]*host.ComponentInstance)}
	if err = cli.openAll(ctx, engine, ioLink, logOut, logErr); err != nil {
		return nil, errors.Join(err, cli.Close(ctx))
	}
	return cli, nil
}

func (cli *cliProvider) Imports() (imports []wacogo.InstantiateOption) {
	for _, name := range cli.order {
		imports = append(imports, wacogo.WithInstanceImport(name, cli.instances[name].Core()))
	}
	return imports
}

func (cli *cliProvider) Close(ctx context.Context) (err error) {
	for index := len(cli.order) - 1; index >= 0; index-- {
		err = errors.Join(err, cli.instances[cli.order[index]].Close(ctx))
	}
	return err
}

func (cli *cliProvider) openAll(
	ctx context.Context,
	engine *wacogo.Engine,
	ioLink *ioProvider,
	logOut io.Writer,
	logErr io.Writer,
) (
	err error,
) {
	environments, createErr := environment.NewInstance(ctx, engine, nil, nil, "")
	if err = cli.add(environment.InterfaceName, environments, createErr); err != nil {
		return err
	}
	exits, createErr := exit.NewInstance(ctx, engine)
	if err = cli.add(exit.InterfaceName, exits, createErr); err != nil {
		return err
	}
	if err = cli.openTerminals(ctx, engine); err != nil {
		return err
	}
	return cli.openStandardStreams(ctx, engine, ioLink, logOut, logErr)
}

func (cli *cliProvider) openTerminals(
	ctx context.Context,
	engine *wacogo.Engine,
) (
	err error,
) {
	input, createErr := terminalinput.NewInstance(ctx, engine)
	if err = cli.add(terminalinput.InterfaceName, input, createErr); err != nil {
		return err
	}
	output, createErr := terminaloutput.NewInstance(ctx, engine)
	if err = cli.add(terminaloutput.InterfaceName, output, createErr); err != nil {
		return err
	}
	terminalIn, createErr := terminalstdin.NewInstance(ctx, engine, input)
	if err = cli.add(terminalstdin.InterfaceName, terminalIn, createErr); err != nil {
		return err
	}
	terminalOut, createErr := terminalstdout.NewInstance(ctx, engine, output)
	if err = cli.add(terminalstdout.InterfaceName, terminalOut, createErr); err != nil {
		return err
	}
	terminalErr, createErr := terminalstderr.NewInstance(ctx, engine, output)
	return cli.add(terminalstderr.InterfaceName, terminalErr, createErr)
}

func (cli *cliProvider) openStandardStreams(
	ctx context.Context,
	engine *wacogo.Engine,
	ioLink *ioProvider,
	logOut io.Writer,
	logErr io.Writer,
) (
	err error,
) {
	in, createErr := stdin.NewInstance(
		ctx,
		engine,
		ioLink.streams,
		ioLink.failure,
		ioLink.poll,
		bytes.NewReader(nil),
	)
	if err = cli.add(stdin.InterfaceName, in, createErr); err != nil {
		return err
	}
	out, createErr := stdout.NewInstance(
		ctx,
		engine,
		ioLink.streams,
		ioLink.failure,
		ioLink.poll,
		logOut,
	)
	if err = cli.add(stdout.InterfaceName, out, createErr); err != nil {
		return err
	}
	failure, createErr := stderr.NewInstance(
		ctx,
		engine,
		ioLink.streams,
		ioLink.failure,
		ioLink.poll,
		logErr,
	)
	return cli.add(stderr.InterfaceName, failure, createErr)
}

func (cli *cliProvider) add(
	name string,
	instance *host.ComponentInstance,
	createErr error,
) (
	err error,
) {
	if createErr != nil {
		return fmt.Errorf("wasi cli: %s: %w", name, createErr)
	}
	cli.order = append(cli.order, name)
	cli.instances[name] = instance
	return nil
}
