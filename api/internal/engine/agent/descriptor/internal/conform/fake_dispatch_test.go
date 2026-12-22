package conform_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"testing"

	"gopkg.in/yaml.v3"
)

const (
	scriptEnv   = "FAKECLI_SCRIPT"
	homeEnv     = "FAKECLI_HOME"
	fakeUserID  = "11111111-2222-4333-8444-555555555555"
	postFlag    = "--post"
	hookFlag    = "--hook"
	versionFlag = "--version"
	helpFlag    = "--help"
	serveVerb   = "app-server"
)

func fakeMain(m *testing.M) {
	if script := os.Getenv(scriptEnv); script != "" {
		os.Exit(runFake(script, os.Args[1:]))
	}
	os.Exit(m.Run())
}

func runFake(
	script string,
	args []string,
) int {
	if len(args) == 2 && args[0] == postFlag {
		return postStdin(args[1])
	}
	raw, err := os.ReadFile(script)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	var played transcript
	if err := yaml.Unmarshal(raw, &played); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	switch {
	case slices.Contains(args, versionFlag):
		say(played.Version + "\n")
		return 0
	case slices.Contains(args, helpFlag):
		say(played.Help + "\n")
		return 0
	case len(args) > 0 && args[0] == serveVerb:
		return fakeServe(played)
	}
	return fakeTUI(played, args)
}

func postStdin(url string) int {
	payload, err := io.ReadAll(os.Stdin)
	if err != nil {
		return 1
	}
	request, err := http.NewRequestWithContext(context.Background(), http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return 1
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return 1
	}
	if err := response.Body.Close(); err != nil {
		return 1
	}
	return 0
}

func say(text string) {
	_, _ = os.Stdout.WriteString(text)
}

func hookCommands(args []string) (commands map[string]string) {
	commands = map[string]string{}
	for index := 0; index+1 < len(args); index++ {
		if args[index] != hookFlag {
			continue
		}
		if name, command, ok := strings.Cut(args[index+1], "="); ok {
			commands[name] = command
		}
	}
	return commands
}

func argAfter(
	args []string,
	flag string,
) string {
	for index := 0; index+1 < len(args); index++ {
		if args[index] == flag {
			return args[index+1]
		}
	}
	return ""
}

func waitForKill() {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGTERM, syscall.SIGHUP)
	<-signals
	os.Exit(0)
}
