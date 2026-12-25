package live

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	domaincli "github.com/char2cs/crowbar/api/tests/flows/client/cli"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	domainboot "github.com/char2cs/crowbar/api/tests/flows/fault/boot"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/variant/boot"
	"github.com/char2cs/crowbar/api/tests/flows/variant/channel"
	"github.com/char2cs/crowbar/api/tests/flows/variant/endpoint"
	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
	"github.com/char2cs/crowbar/api/tests/flows/variant/shipped"
)

const hostsDirName = "hosts"

var ErrNoBuild = errors.New("variant: no develop build is configured for the host")

func (l Live) hostRuntime(
	remote arrange.HostFixture,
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
	declared []arrange.Fixture,
	workdir string,
	app sandbox.Home,
	scope *ledger.Scope,
	stack *Cleanups,
) (
	hosts map[string]endpoint.Host,
	err error,
) {
	hosts = map[string]endpoint.Host{}
	for _, remote := range remoteHosts(declared) {
		if hosts[remote.Name], err = l.startHost(ctx, remote, workdir, app, scope, stack); err != nil {
			return nil, fmt.Errorf("start host %q: %w", remote.Name, err)
		}
	}
	return hosts, nil
}

func (l Live) startHost(
	ctx context.Context,
	remote arrange.HostFixture,
	workdir string,
	app sandbox.Home,
	scope *ledger.Scope,
	stack *Cleanups,
) (
	started endpoint.Host,
	err error,
) {
	binary, version, err := l.hostRuntime(remote)
	if err != nil {
		return endpoint.Host{}, err
	}
	home, err := sandbox.NewHome(ctx, filepath.Join(workdir, hostsDirName, remote.Name), binary.Path)
	if err != nil {
		return endpoint.Host{}, err
	}
	if remote.Build == "" {
		if err = l.warm(ctx, home); err != nil {
			return endpoint.Host{}, err
		}
	}
	spec := engine.Spec{Binary: binary, Home: home, Dir: sandbox.LaunchDir, Version: version, Timeouts: l.config.Timeouts}
	url, err := l.hostEndpoint(ctx, remote, &spec)
	if err != nil {
		return endpoint.Host{}, err
	}
	engineHost := domainboot.NewHost(spec, l.config.Start)
	if err = engineHost.Boot(ctx); err != nil {
		return endpoint.Host{}, err
	}
	stack.Add(stopper(engineHost))
	if url == "" {
		if url, err = boot.AddressOf(engineHost); err != nil {
			return endpoint.Host{}, err
		}
	}
	prepared := boot.HostBoot{Name: remote.Name, Home: home, Engine: engineHost, Url: url, Binary: binary, Version: version}
	started, err = l.pairHost(ctx, prepared, scope, stack)
	if err != nil || !remote.Paired {
		return started, err
	}
	return started, l.seedPairedApp(ctx, app, prepared)
}

func (l Live) pairHost(
	ctx context.Context,
	prepared boot.HostBoot,
	scope *ledger.Scope,
	stack *Cleanups,
) (
	paired endpoint.Host,
	err error,
) {
	home := prepared.Home
	cli := domaincli.CLI{Binary: prepared.Binary.Path, Dir: sandbox.LaunchDir, Env: home.Env(nil)}
	code, err := mintFor(ctx, cli, prepared.Url)
	if err != nil {
		return endpoint.Host{}, err
	}
	link, err := channel.DialLink(ctx, l.config.Resolver, cli, prepared.Version, locateEngine(prepared.Engine), home.TLSCert(), home.Logs)
	if err != nil {
		return endpoint.Host{}, err
	}
	stack.Add(func(context.Context) error { return link.Close() })
	scope.Set(arrange.HostURL(prepared.Name), prepared.Url)
	if code != "" {
		scope.Set(arrange.HostCode(prepared.Name), code)
	}
	return endpoint.Host{Link: link, Commands: cli}, nil
}

func (l Live) seedPairedApp(
	ctx context.Context,
	app sandbox.Home,
	prepared boot.HostBoot,
) error {
	cli := domaincli.CLI{Binary: prepared.Binary.Path, Dir: sandbox.LaunchDir, Env: prepared.Home.Env(nil)}
	code, err := mintFor(ctx, cli, prepared.Url)
	if err != nil {
		return err
	}
	link, err := channel.DeviceLinkTo(prepared.Url, prepared.Home.TLSCert())
	if err != nil {
		return err
	}
	old := shipped.Old{Name: prepared.Name, Address: prepared.Url, Cert: prepared.Home.TLSCert(), Code: code, Link: link}
	return shipped.PairedHost(ctx, l.config.Resolver, app, old)
}

func mintFor(
	ctx context.Context,
	cli domaincli.CLI,
	address string,
) (
	code string,
	err error,
) {
	if client.IsUnixAddress(address) {
		return "", nil
	}
	return domaincli.MintCode(ctx, cli)
}

func (l Live) hostEndpoint(
	ctx context.Context,
	remote arrange.HostFixture,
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
	declared []arrange.Fixture,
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
	declared []arrange.Fixture,
) (
	remotes []arrange.HostFixture,
) {
	for _, fixture := range declared {
		remotes = append(remotes, fixture.Hosts...)
	}
	return remotes
}

func listensOnDevice(
	declared []arrange.Fixture,
) bool {
	for _, fixture := range declared {
		if fixture.Engine != nil && hasDeviceListener(fixture.Engine.Listen) {
			return true
		}
	}
	return false
}

func hasDeviceListener(
	listen []condition.Listener,
) bool {
	for _, listener := range listen {
		if listener != condition.ListenerUnix {
			return true
		}
	}
	return false
}
