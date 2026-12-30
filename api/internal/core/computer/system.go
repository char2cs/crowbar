package computer

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"github.com/godbus/dbus/v5"
)

const (
	sharingTool    = "/usr/sbin/scutil"
	sharingSetting = "ComputerName"
	localSetting   = "LocalHostName"
	avahiService   = "org.freedesktop.Avahi"
	avahiNameCall  = "org.freedesktop.Avahi.Server.GetHostNameFqdn"
)

func System(
	ctx context.Context,
) string {
	return Name(ctx, runtime.GOOS, sharingName, os.Hostname)
}

func sharingName(
	ctx context.Context,
) (
	name []byte,
	err error,
) {
	return exec.CommandContext(ctx, sharingTool, "--get", sharingSetting).Output()
}

func SystemLocal(
	ctx context.Context,
) string {
	return LocalName(ctx, runtime.GOOS, localHostName, avahiName)
}

func localHostName(
	ctx context.Context,
) (
	name []byte,
	err error,
) {
	return exec.CommandContext(ctx, sharingTool, "--get", localSetting).Output()
}

func avahiName(
	ctx context.Context,
) (
	name string,
	err error,
) {
	bus, err := dbus.ConnectSystemBus(dbus.WithContext(ctx))
	if err != nil {
		return "", fmt.Errorf("computer: system bus: %w", err)
	}
	defer func() { err = errors.Join(err, bus.Close()) }()
	call := bus.Object(avahiService, "/").CallWithContext(ctx, avahiNameCall, dbus.FlagNoAutoStart)
	if err = call.Store(&name); err != nil {
		return "", fmt.Errorf("computer: ask avahi: %w", err)
	}
	return name, nil
}
