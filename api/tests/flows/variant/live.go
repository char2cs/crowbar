package variant

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/client/cli"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/provider"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/engine/stage"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/stepkind"
	"github.com/char2cs/crowbar/api/tests/flows/fault"
	"github.com/char2cs/crowbar/api/tests/flows/fault/arm"
	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"
	"github.com/char2cs/crowbar/api/tests/flows/fault/crash"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

const (
	workdirPattern = "flow-*"
	engineLogName  = "engine.log"
	kill9Wait      = 60 * time.Second
	repetitionFmt  = "%s-%s-%s-%s"
)

type Live struct {
	config Config
}

func NewLive(
	config Config,
) Live {
	return Live{config: config}
}

func (l Live) Open(
	ctx context.Context,
	job Job,
) (
	session Session,
	err error,
) {
	var stack cleanups
	session, err = l.assemble(ctx, job, &stack)
	if err != nil {
		return Session{}, errors.Join(err, stack.Run(ctx))
	}
	session.Close = stack.Run
	return session, nil
}

func (l Live) assemble(
	ctx context.Context,
	job Job,
	stack *cleanups,
) (
	session Session,
	err error,
) {
	workdir, err := l.prepareWorkdir(ctx, job, stack)
	if err != nil {
		return Session{}, err
	}
	home, err := sandbox.NewHome(workdir)
	if err != nil {
		return Session{}, fmt.Errorf("assemble: %w", err)
	}
	placement, err := place(ctx, l.config.Fixtures, workdir, job.Scenario.Given)
	if err != nil {
		return Session{}, fmt.Errorf("assemble: %w", err)
	}
	if err = stage.InstallDescriptors(home, placement.Descriptors); err != nil {
		return Session{}, fmt.Errorf("assemble: %w", err)
	}
	if placement.Host, placement.DeviceURL, err = l.mainDevice(ctx, job.Scenario.Given); err != nil {
		return Session{}, fmt.Errorf("assemble: %w", err)
	}
	if placement.Path, err = isolatedPath(workdir, job.Scenario, placement.Missing); err != nil {
		return Session{}, fmt.Errorf("assemble: %w", err)
	}
	if job.Case.Variant == scenario.VariantProviderHang {
		placement.Provider = providerScript(l.config.Fixtures, string(stepkind.KindHang))
	}
	if placement.Provider != "" {
		isolated, isolateErr := sandbox.IsolateProvider(workdir, placement.Provider)
		if isolateErr != nil {
			return Session{}, fmt.Errorf("assemble: %w", isolateErr)
		}
		placement.Provider, placement.ClaudeConfig = isolated.Script, isolated.ClaudeConfig
	}
	spec := l.specFor(home, placement, job.Scenario)
	host := boot.NewHost(spec, l.config.Start)
	if err = host.Boot(ctx); err != nil {
		return Session{}, fmt.Errorf("assemble: %w", err)
	}
	stack.Add(stopper(host))
	session, err = l.connect(ctx, job, host, home, placement, stack)
	if err != nil {
		return Session{}, err
	}
	session, err = l.populate(ctx, job, session, placement, stack)
	if err != nil {
		return Session{}, err
	}
	return l.attachShell(ctx, job, session, shellHome{host: host, home: home}, stack)
}

func (l Live) attachShell(
	ctx context.Context,
	job Job,
	session Session,
	at shellHome,
	stack *cleanups,
) (
	attached Session,
	err error,
) {
	session.Shell, err = l.launchShell(ctx, job, at.host, at.home, stack)
	if err != nil {
		return Session{}, fmt.Errorf("assemble: %w", err)
	}
	session.Keep = l.keeper(ctx, job, at.home, session.Shell)
	return session, nil
}

func (l Live) connect(
	ctx context.Context,
	job Job,
	host *boot.Host,
	home sandbox.Home,
	placement Placement,
	stack *cleanups,
) (
	session Session,
	err error,
) {
	cli := cli.CLI{Binary: l.config.Binary.Path, Dir: home.Root, Env: home.Env(l.specFor(home, placement, job.Scenario).Env)}
	locate, drop, err := l.routeLink(ctx, job, host, stack)
	if err != nil {
		return Session{}, fmt.Errorf("assemble: %w", err)
	}
	link, err := dialLink(ctx, l.config.Resolver, cli, l.config.Version, locate, home.Logs)
	if err != nil {
		return Session{}, fmt.Errorf("assemble: %w", err)
	}
	stack.Add(func(context.Context) error { return link.Close() })
	watch, err := link.Watch(ctx)
	if err != nil {
		return Session{}, fmt.Errorf("assemble: %w", err)
	}
	stack.Add(func(context.Context) error { return watch.Close() })
	if drop != nil {
		drop.streams = link
	}
	restart := &reopenAfter{fault: crash.NewRestart(host), streams: link}
	corrupt := &reopenAfter{fault: crash.NewCorruptLedger(host, home.Root), streams: link}
	control := extensionControl{
		resolver: l.config.Resolver,
		link:     link,
		commands: cli,
		version:  l.config.Version,
		packages: filepath.Join(l.config.Testdata, ExtensionsDir),
	}
	device, err := deviceLinkTo(placement.DeviceURL)
	if err != nil {
		return Session{}, fmt.Errorf("assemble: %w", err)
	}
	return Session{
		Version:    l.config.Version,
		Root:       placement.Root(),
		Resolver:   l.config.Resolver,
		Link:       link,
		Device:     device,
		Streams:    link,
		Commands:   cli,
		Faults:     fault.NewInjector(crash.NewKill9(host, watch, boot.KillGroup, kill9Wait), restart, dropHandler(drop), corrupt, arm.NewEngineError(locateEngine(host))),
		Engine:     arm.NewEngineClock(locateEngine(host)),
		Health:     hostHealth{host: host},
		Extensions: Extensions{Toggler: control, Crasher: control, Reinstaller: control, Approver: control},
	}, nil
}

func (l Live) prepareWorkdir(
	ctx context.Context,
	job Job,
	stack *cleanups,
) (
	string,
	error,
) {
	created, err := os.MkdirTemp(l.config.Scratch, workdirPattern)
	if err != nil {
		return "", fmt.Errorf("prepare workdir: %w", err)
	}
	stack.Add(func(context.Context) error {
		return errors.Join(os.RemoveAll(created), os.RemoveAll(created+backingSuffix))
	})
	mounter := l.mounterFor(job.Case.Variant)
	if mounter == nil {
		return created, nil
	}
	release, err := mounter.Mount(ctx, created)
	if err != nil {
		return "", fmt.Errorf("prepare workdir: %w", err)
	}
	stack.Add(release)
	return created, nil
}

func (l Live) mounterFor(
	variant scenario.Variant,
) Mounter {
	mounters := map[scenario.Variant]Mounter{
		scenario.VariantDiskFull: l.config.DiskFull,
		scenario.VariantSlowFS:   l.config.SlowFS,
	}
	return mounters[variant]
}

func isolatedPath(
	workdir string,
	declared scenario.Scenario,
	missing []string,
) (
	path string,
	err error,
) {
	if !declared.Real() {
		return provider.IsolatePath(workdir, missing)
	}
	if len(missing) == 0 {
		return "", nil
	}
	return provider.PrunePath(workdir, missing)
}

func (l Live) specFor(
	home sandbox.Home,
	placement Placement,
	declared scenario.Scenario,
) (
	spec engine.Spec,
) {
	env := map[string]string{}
	if placement.Provider != "" {
		env[script.EnvScript] = placement.Provider
		env[sandbox.EnvClaudeConfig] = placement.ClaudeConfig
	}
	if placement.Path != "" {
		env[sandbox.EnvPath] = placement.Path
	}
	spec = engine.Spec{
		Binary:   l.config.Binary,
		Home:     home,
		Env:      env,
		Version:  l.config.Version,
		Timeouts: l.config.Timeouts,
		Host:     placement.Host,
	}
	if !declared.Real() {
		spec.Fakes = provider.FakesDir()
	}
	return spec
}

func (l Live) launchShell(
	ctx context.Context,
	job Job,
	host *boot.Host,
	home sandbox.Home,
	stack *cleanups,
) (
	shell Shell,
	err error,
) {
	if job.Case.Surface != scenario.SurfaceShell && job.Case.Surface != scenario.SurfacePane {
		return Shell{}, nil
	}
	address, err := addressOf(host)
	if err != nil {
		return Shell{}, err
	}
	shell, stop, err := l.config.Launch(ctx, address, home)
	if err != nil {
		return Shell{}, err
	}
	stack.Add(stop)
	return shell, nil
}

func (l Live) keeper(
	ctx context.Context,
	job Job,
	home sandbox.Home,
	shell Shell,
) func() error {
	artifacts := stage.Artifacts{Dir: filepath.Join(l.config.Artifacts.Dir, jobDirName(job))}
	return func() error {
		return errors.Join(
			artifacts.KeepFile(engineLogName, home.LogPath()),
			artifacts.KeepFile(streamCaptureName, filepath.Join(home.Logs, streamCaptureName)),
			keepScreenshot(ctx, artifacts, shell),
		)
	}
}

func jobDirName(
	job Job,
) string {
	return fmt.Sprintf(repetitionFmt, job.Case.ID, job.Case.Surface, job.Case.Variant, strconv.Itoa(job.Repetition))
}

func stopper(
	host *boot.Host,
) func(ctx context.Context) error {
	return host.Stop
}
