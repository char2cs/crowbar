package live

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	domaincli "github.com/char2cs/crowbar/api/tests/flows/client/cli"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/provider"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	domainstage "github.com/char2cs/crowbar/api/tests/flows/engine/stage"
	"github.com/char2cs/crowbar/api/tests/flows/fake"
	"github.com/char2cs/crowbar/api/tests/flows/fake/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fault"
	"github.com/char2cs/crowbar/api/tests/flows/fault/arm"
	domainboot "github.com/char2cs/crowbar/api/tests/flows/fault/boot"
	"github.com/char2cs/crowbar/api/tests/flows/fault/crash"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/variant/boot"
	"github.com/char2cs/crowbar/api/tests/flows/variant/bundled"
	"github.com/char2cs/crowbar/api/tests/flows/variant/channel"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/look"
	"github.com/char2cs/crowbar/api/tests/flows/variant/operator"
	"github.com/char2cs/crowbar/api/tests/flows/variant/refuse"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
	"github.com/char2cs/crowbar/api/tests/flows/variant/volume"
)

const (
	workdirPattern = "flow-*"
	engineLogName  = "engine.log"
	daemonLogDir   = "logs"
	daemonLogName  = "daemon.log"
	kill9Wait      = 60 * time.Second
	repetitionFmt  = "%s-%s-%s-%s"
)

type Live struct {
	config Config
	warmed *warmEngine
}

func NewLive(
	config Config,
) Live {
	return Live{config: config, warmed: &warmEngine{}}
}

func (l Live) Open(
	ctx context.Context,
	job verdict.Job,
) (
	session stage.Session,
	err error,
) {
	var stack Cleanups
	session, slowDown, err := l.assemble(ctx, job, &stack)
	if err != nil {
		return stage.Session{}, errors.Join(err, stack.Run(ctx))
	}
	slowDown()
	session.Close = stack.Run
	return session, nil
}

func (l Live) assemble(
	ctx context.Context,
	job verdict.Job,
	stack *Cleanups,
) (
	session stage.Session,
	slowDown func(),
	err error,
) {
	workdir, slowDown, err := l.prepareWorkdir(ctx, job, stack)
	if err != nil {
		return stage.Session{}, nil, err
	}
	home, err := l.homeFor(ctx, job, workdir)
	if err != nil {
		return stage.Session{}, nil, fmt.Errorf("assemble: %w", err)
	}
	placement, err := bundled.Place(ctx, l.config.Fixtures, workdir, job.Scenario.Given)
	if err != nil {
		return stage.Session{}, nil, fmt.Errorf("assemble: %w", err)
	}
	if err = domainstage.InstallDescriptors(home, placement.Descriptors); err != nil {
		return stage.Session{}, nil, fmt.Errorf("assemble: %w", err)
	}
	if placement.Host, placement.DeviceURL, err = l.mainDevice(ctx, job.Scenario.Given); err != nil {
		return stage.Session{}, nil, fmt.Errorf("assemble: %w", err)
	}
	if placement.Path, err = isolatedPath(workdir, job.Scenario, placement.Missing); err != nil {
		return stage.Session{}, nil, fmt.Errorf("assemble: %w", err)
	}
	if job.Case.Variant == condition.VariantProviderHang {
		placement.Provider = bundled.ProviderScript(l.config.Fixtures, string(contract.KindHang))
	}
	if placement.Provider != "" {
		isolated, isolateErr := sandbox.IsolateProvider(workdir, placement.Provider)
		if isolateErr != nil {
			return stage.Session{}, nil, fmt.Errorf("assemble: %w", isolateErr)
		}
		placement.Provider, placement.ClaudeConfig = isolated.Script, isolated.ClaudeConfig
	}
	spec := l.specFor(home, placement, job.Scenario)
	appBoot := boot.NewAppBoot(l.config.Launch)
	start := l.config.Start
	if appOwnsEngine(job) {
		start = appBoot.Start
	}
	host := domainboot.NewHost(spec, start)
	if err = host.Boot(ctx); err != nil {
		return stage.Session{}, nil, fmt.Errorf("assemble: %w", err)
	}
	stack.Add(stopper(host))
	session, err = l.connect(ctx, job, host, home, placement, stack)
	if err != nil {
		return stage.Session{}, nil, err
	}
	session, err = l.populate(ctx, job, session, placement, home, stack)
	if err != nil {
		return stage.Session{}, nil, err
	}
	session, err = l.attachShell(ctx, job, session, home, appBoot, stack)
	if job.Case.Variant == condition.VariantDiskFull {
		session.Disk = volume.NewFiller(workdir, volume.CreateFile)
	}
	return session, slowDown, err
}

func (l Live) attachShell(
	ctx context.Context,
	job verdict.Job,
	session stage.Session,
	home sandbox.Home,
	appBoot *boot.AppBoot,
	stack *Cleanups,
) (
	attached stage.Session,
	err error,
) {
	session.Shell, err = l.shellFor(ctx, job, home, appBoot, stack)
	if err != nil {
		return stage.Session{}, fmt.Errorf("assemble: %w", err)
	}
	session.Keep = l.keeper(ctx, job, home, session.Shell)
	return session, nil
}

func (l Live) shellFor(
	ctx context.Context,
	job verdict.Job,
	home sandbox.Home,
	appBoot *boot.AppBoot,
	stack *Cleanups,
) (
	shell desk.Shell,
	err error,
) {
	if appOwnsEngine(job) {
		return appBoot.Shell(), nil
	}
	return l.launchShell(ctx, job, home, stack)
}

func (l Live) connect(
	ctx context.Context,
	job verdict.Job,
	host *domainboot.Host,
	home sandbox.Home,
	placement bundled.Placement,
	stack *Cleanups,
) (
	session stage.Session,
	err error,
) {
	cli := domaincli.CLI{Binary: l.config.Binary.Path, Dir: sandbox.LaunchDir, Env: home.Env(l.specFor(home, placement, job.Scenario).Env)}
	locate, drop, err := l.routeLink(ctx, job, host, stack)
	if err != nil {
		return stage.Session{}, fmt.Errorf("assemble: %w", err)
	}
	link, err := channel.DialLink(ctx, l.config.Resolver, cli, l.config.Version, locate, home.TLSCert(), home.Logs)
	if err != nil {
		return stage.Session{}, fmt.Errorf("assemble: %w", err)
	}
	stack.Add(func(context.Context) error { return link.Close() })
	watch, err := link.Watch(ctx)
	if err != nil {
		return stage.Session{}, fmt.Errorf("assemble: %w", err)
	}
	stack.Add(func(context.Context) error { return watch.Close() })
	if drop != nil {
		drop.streams = link
	}
	kill9 := kill9Of(job, host, watch)
	restart := engineFault(job, &channel.ReopenAfter{Fault: crash.NewRestart(host), Streams: link})
	corrupt := engineFault(job, &channel.ReopenAfter{Fault: crash.NewCorruptLedger(host, home.Crowbar), Streams: link})
	control := refuse.ExtensionControl{
		Resolver: l.config.Resolver,
		Link:     link,
		Commands: cli,
		Version:  l.config.Version,
		Packages: filepath.Join(l.config.Testdata, bundled.ExtensionsDir),
	}
	device, err := channel.DeviceLinkTo(placement.DeviceURL, home.TLSCert())
	if err != nil {
		return stage.Session{}, fmt.Errorf("assemble: %w", err)
	}
	return stage.Session{
		Version:    l.config.Version,
		Root:       placement.Root(),
		Resolver:   l.config.Resolver,
		Link:       link,
		Device:     device,
		Streams:    link,
		Commands:   cli,
		Faults:     fault.NewInjector(kill9, restart, dropHandler(drop), corrupt, arm.NewEngineError(locateEngine(host))),
		Engine:     arm.NewEngineClock(locateEngine(host)),
		Health:     boot.HostHealth{Host: host},
		Extensions: operator.Extensions{Toggler: control, Crasher: control, Reinstaller: control, Approver: control},
	}, nil
}

func (l Live) prepareWorkdir(
	ctx context.Context,
	job verdict.Job,
	stack *Cleanups,
) (
	string,
	func(),
	error,
) {
	created, err := os.MkdirTemp(l.config.Scratch, workdirPattern)
	if err != nil {
		return "", nil, fmt.Errorf("prepare workdir: %w", err)
	}
	stack.Add(func(context.Context) error {
		return errors.Join(os.RemoveAll(created), os.RemoveAll(created+volume.BackingSuffix))
	})
	mounter := l.mounterFor(job.Case.Variant)
	if mounter == nil {
		return created, func() {}, nil
	}
	release, slowDown, err := mounter.Mount(ctx, created)
	if err != nil {
		return "", nil, fmt.Errorf("prepare workdir: %w", err)
	}
	stack.Add(release)
	return created, slowDown, nil
}

func (l Live) homeFor(
	ctx context.Context,
	job verdict.Job,
	workdir string,
) (
	home sandbox.Home,
	err error,
) {
	home, err = sandbox.NewHome(ctx, workdir, l.config.Binary.Path)
	if err != nil || !l.startsWarm(job) {
		return home, err
	}
	return home, l.warm(ctx, home)
}

func (l Live) startsWarm(
	job verdict.Job,
) bool {
	return job.Case.ID != coldStartID && l.mounterFor(job.Case.Variant) == nil
}

func (l Live) mounterFor(
	variant condition.Variant,
) volume.Mounter {
	mounters := map[condition.Variant]volume.Mounter{
		condition.VariantDiskFull: l.config.DiskFull,
		condition.VariantSlowFS:   l.config.SlowFS,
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
	placement bundled.Placement,
	declared scenario.Scenario,
) (
	spec engine.Spec,
) {
	env := map[string]string{}
	if placement.Provider != "" {
		env[fake.EnvScript] = placement.Provider
		env[sandbox.EnvClaudeConfig] = placement.ClaudeConfig
	}
	if placement.Path != "" {
		env[sandbox.EnvPath] = placement.Path
	}
	if lost := arrange.LostStreamsOf(declared.Given); lost > 0 {
		env[boot.EnvLostStreams] = strconv.Itoa(lost)
	}
	spec = engine.Spec{
		Binary:   l.config.Binary,
		Home:     home,
		Dir:      sandbox.LaunchDir,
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
	job verdict.Job,
	home sandbox.Home,
	stack *Cleanups,
) (
	shell desk.Shell,
	err error,
) {
	if !drivesApp(job) {
		return desk.Shell{}, nil
	}
	shell, stop, err := l.config.Launch(ctx, nil, home)
	if err != nil {
		return desk.Shell{}, err
	}
	stack.Add(stop)
	return desk.Settled(ctx, shell)
}

func drivesApp(
	job verdict.Job,
) bool {
	return job.Case.Surface == kind.SurfaceShell || job.Case.Surface == kind.SurfacePane
}

func appOwnsEngine(
	job verdict.Job,
) bool {
	return drivesApp(job) && arrange.AppOwnsEngine(job.Scenario.Given)
}

func kill9Of(
	job verdict.Job,
	host *domainboot.Host,
	watch domainboot.EventSource,
) fault.Handler {
	if appOwnsEngine(job) {
		return crash.NewAppKill9(host, domainboot.KillProcess)
	}
	return crash.NewKill9(host, watch, domainboot.KillGroup, kill9Wait)
}

func engineFault(
	job verdict.Job,
	handler fault.Handler,
) fault.Handler {
	if appOwnsEngine(job) {
		return fault.NewRefusal(fault.ErrAppOwnedEngine)
	}
	return handler
}

func (l Live) keeper(
	ctx context.Context,
	job verdict.Job,
	home sandbox.Home,
	shell desk.Shell,
) func() error {
	artifacts := domainstage.Artifacts{Dir: filepath.Join(l.config.Artifacts.Dir, jobDirName(job))}
	engineLog := home.LogPath()
	if appOwnsEngine(job) {
		engineLog = filepath.Join(home.Crowbar, daemonLogDir, daemonLogName)
	}
	return func() error {
		return errors.Join(
			artifacts.KeepFile(engineLogName, engineLog),
			keepShellLog(artifacts, shell),
			artifacts.KeepFile(channel.StreamCaptureName, filepath.Join(home.Logs, channel.StreamCaptureName)),
			look.KeepScreenshot(ctx, artifacts, shell),
		)
	}
}

func keepShellLog(
	artifacts domainstage.Artifacts,
	shell desk.Shell,
) error {
	if shell.Log == "" {
		return nil
	}
	return artifacts.KeepFile(filepath.Base(shell.Log), shell.Log)
}

func jobDirName(
	job verdict.Job,
) string {
	return fmt.Sprintf(repetitionFmt, job.Case.ID, job.Case.Surface, job.Case.Variant, strconv.Itoa(job.Repetition))
}

func stopper(
	host *domainboot.Host,
) func(ctx context.Context) error {
	return host.Stop
}
