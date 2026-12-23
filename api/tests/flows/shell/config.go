package shell

import (
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
)

const (
	EnvBinary   = "CROWBAR_FLOWS_SHELL"
	EnvXvfb     = "CROWBAR_FLOWS_XVFB"
	EnvWM       = "CROWBAR_FLOWS_WM"
	EnvXprop    = "CROWBAR_FLOWS_XPROP"
	EnvXwd      = "CROWBAR_FLOWS_XWD"
	EnvDBus     = "CROWBAR_FLOWS_DBUS"
	EnvKeyring  = "CROWBAR_FLOWS_KEYRING"
	EnvSecrets  = "CROWBAR_FLOWS_SECRET_TOOL"
	EnvPanesDir = "CROWBAR_FLOWS_PANES_DIR"
	EnvPane     = "CROWBAR_FLOWS_PANE"
)

type Config struct {
	Binary    string
	Xvfb      string
	WM        string
	Xprop     string
	Xwd       string
	DBus      string
	Keyring   string
	Secrets   string
	APIBinary string
	PanesDir  string
	Pane      string
	Env       map[string]string
	Timeouts  engine.Timeouts
}

func ConfigFromEnv(
	lookup func(string) string,
	api daemon.Binary,
	timeouts engine.Timeouts,
) Config {
	return Config{
		Binary:    strings.TrimSpace(lookup(EnvBinary)),
		Xvfb:      strings.TrimSpace(lookup(EnvXvfb)),
		WM:        strings.TrimSpace(lookup(EnvWM)),
		Xprop:     strings.TrimSpace(lookup(EnvXprop)),
		Xwd:       strings.TrimSpace(lookup(EnvXwd)),
		DBus:      strings.TrimSpace(lookup(EnvDBus)),
		Keyring:   strings.TrimSpace(lookup(EnvKeyring)),
		Secrets:   strings.TrimSpace(lookup(EnvSecrets)),
		APIBinary: api.Path,
		PanesDir:  strings.TrimSpace(lookup(EnvPanesDir)),
		Pane:      strings.TrimSpace(lookup(EnvPane)),
		Timeouts:  timeouts,
	}
}
