package suite

import "github.com/char2cs/crowbar/api/tests/flows/storm/internal/prepare"

const (
	askScript     = "claude-ask.yaml"
	echoScript    = "claude-echo.yaml"
	compactScript = "claude-compact.yaml"
	longScript    = "claude-long.yaml"
	shellScript   = "claude-shell.yaml"
	trustScript   = "claude-trust.yaml"
)

func Provisions() map[string]prepare.Provision {
	return map[string]prepare.Provision{
		"client.delete":                    {Prepare: pairClient},
		"pair.code":                        {Prepare: openDevices},
		"extension.action":                 {Prepare: seedRepo},
		"git.action":                       {Prepare: seedRepo},
		"home.folder.delete":               {Prepare: seedFolder},
		"home.folder.update":               {Prepare: seedFolder},
		"home.terminal.delete":             {Prepare: seedTerminal},
		"home.thread.attachment.complete":  {Prepare: seedUpload},
		"home.thread.choice-answer":        {Provider: askScript, Prepare: askPermission},
		"home.thread.compact":              {Provider: compactScript, Prepare: finishTurn},
		"home.thread.prompt":               {Settle: endTurn},
		"thread.prompt":                    {Settle: endTurn},
		"home.thread.resume":               {Settle: endTurn},
		"home.thread.unqueue":              {Provider: longScript, Prepare: queueBehindTurn},
		"home.thread.retract":              {Provider: longScript, Prepare: startLongTurn},
		"home.thread.shell-stop":           {Provider: shellScript, Prepare: startShell},
		"home.thread.switch":               {Provider: echoScript, Prepare: finishTurn},
		"home.thread.terminal-wait-answer": {Provider: trustScript, Prepare: waitOnTrust},
		"settings.chat.descriptor.delete":  {Prepare: seedDescriptor},
	}
}
