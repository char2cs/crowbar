package variant

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/client/cli"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

const hostsDirName = "hosts"

var ErrNoBuild = errors.New("variant: no develop build is configured for the host")

func (l Live) hostRuntime(
	remote scenario.HostFixture,
) (
	binary daemon.Binary,
	version daemon.APIVersion,
	err error,
) {
	if remote.Build == "" {
		return l.config.Binary, l.config.Version, nil
	}
	binary, found := l.config.Builds[remote.Build]
	if !found {
		return daemon.Binary{}, "", fmt.Errorf("host build %q: %w", string(remote.Build), ErrNoBuild)
	}
	return binary, daemon.V0, nil
}

func (l Live) startHosts(
	ctx context.Context,
	declared []scenario.Fixture,
	workdir string,
	scope *Scope,
	stack *cleanups,
) (
	hosts map[string]Host,
	err error,
) {
	hosts = map[string]Host{}
	for _, remote := range remoteHosts(declared) {
		if hosts[remote.Name], err = l.startHost(ctx, remote, workdir, scope, stack); err != nil {
			return nil, fmt.Errorf("start host %q: %w", remote.Name, err)
		}
	}
	return hosts, nil
}

func (l Live) startHost(
	ctx context.Context,
	remote scenario.HostFixture,
	workdir string,
	scope *Scope,
	stack *cleanups,
) (
	started Host,
	err error,
) {
	home, err := sandbox.NewHome(filepath.Join(workdir, hostsDirName, remote.Name))
	if err != nil {
		return Host{}, err
	}
	binary, version, err := l.hostRuntime(remote)
	if err != nil {
		return Host{}, err
	}
	spec := engine.Spec{Binary: binary, Home: home, Version: version, Timeouts: l.config.Timeouts}
	url, err := l.hostEndpoint(ctx, remote, &spec)
	if err != nil {
		return Host{}, err
	}
	engineHost := boot.NewHost(spec, l.config.Start)
	if err = engineHost.Boot(ctx); err != nil {
		return Host{}, err
	}
	stack.Add(stopper(engineHost))
	if url == "" {
		if url, err = addressOf(engineHost); err != nil {
			return Host{}, err
		}
	}
	boot := hostBoot{name: remote.Name, home: home, engine: engineHost, url: url, binary: binary, version: version}
	return l.pairHost(ctx, boot, scope, stack)
}

func (l Live) pairHost(
	ctx context.Context,
	boot hostBoot,
	scope *Scope,
	stack *cleanups,
) (
	paired Host,
	err error,
) {
	home := boot.home
	command := cli.CLI{Binary: boot.binary.Path, Dir: home.Root, Env: home.Env(nil)}
	code, err := mintFor(ctx, command, boot.url)
	if err != nil {
		return Host{}, err
	}
	link, err := dialLink(ctx, l.config.Resolver, command, boot.version, locateEngine(boot.engine), home.Logs)
	if err != nil {
		return Host{}, err
	}
	stack.Add(func(context.Context) error { return link.Close() })
	scope.Set(scenario.HostURL(boot.name), boot.url)
	if code != "" {
		scope.Set(scenario.HostCode(boot.name), code)
	}
	return Host{Link: link, Commands: command}, nil
}

func mintFor(
	ctx context.Context,
	command cli.CLI,
	address string,
) (
	code string,
	err error,
) {
	if client.IsUnixAddress(address) {
		return "", nil
	}
	return cli.MintCode(ctx, command)
}

func (l Live) hostEndpoint(
	ctx context.Context,
	remote scenario.HostFixture,
	spec *engine.Spec,
) (
	url string,
	err error,
) {
	if !remote.TLS {
		return "", nil
	}
	spec.Host, url, err = deviceListener(ctx)
	return url, err
}

func (l Live) mainDevice(
	ctx context.Context,
	declared []scenario.Fixture,
) (
	flag string,
	url string,
	err error,
) {
	if !listensOnDevice(declared) {
		return "", "", nil
	}
	return deviceListener(ctx)
}

func deviceListener(
	ctx context.Context,
) (
	flag string,
	url string,
	err error,
) {
	port, err := sandbox.FreePort(ctx)
	if err != nil {
		return "", "", err
	}
	flag, url = sandbox.DeviceListener(port)
	return flag, url, nil
}

func remoteHosts(
	declared []scenario.Fixture,
) (
	remotes []scenario.HostFixture,
) {
	for _, fixture := range declared {
		remotes = append(remotes, fixture.Hosts...)
	}
	return remotes
}

func listensOnDevice(
	declared []scenario.Fixture,
) bool {
	for _, fixture := range declared {
		if fixture.Engine != nil && hasDeviceListener(fixture.Engine.Listen) {
			return true
		}
	}
	return false
}

func hasDeviceListener(
	listen []scenario.Listener,
) bool {
	for _, listener := range listen {
		if listener != scenario.ListenerUnix {
			return true
		}
	}
	return false
}
