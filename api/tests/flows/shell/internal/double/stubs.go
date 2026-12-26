package double

import (
	"bufio"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/char2cs/crowbar/api/tests/flows/engine/reap"
	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"
)

const (
	busFD      = 3
	logMode    = 0o600
	stubXWDHex = "000000640000000700000002000000180000000200000001000000000000000000000020000000000000002000000020000000080000000400ff00000000ff00000000ff000000080000010000000000000000020000000100000000000000000000000030201000c0b0a000"
)

func Dispatch() {
	switch stubMode() {
	case StubShell:
		runStubShell()
	case StubKeyring:
		os.Exit(0)
	case StubXvfb:
		runStubXvfb()
	case StubBus:
		runStubBus()
	case StubHang:
		testkit.Block()
	case StubOwner:
		RunBusOwner()
	}
}

func stubMode() string {
	if slices.Contains(os.Args, "--daemonize") {
		return StubKeyring
	}
	mode := os.Getenv(StubEnv)
	if mode != StubHang && slices.Contains(os.Args, "--print-address=3") {
		return StubBus
	}
	startedBare := mode == "" && len(os.Args) == 1
	if startedBare {
		return StubXvfb
	}
	return mode
}

func runStubXvfb() {
	answerXTools()
	for index, arg := range os.Args {
		if arg != "-displayfd" || index+1 >= len(os.Args) {
			continue
		}
		fd, err := strconv.Atoi(os.Args[index+1])
		if err != nil {
			os.Exit(1)
		}
		if _, err = os.NewFile(uintptr(fd), "displayfd").WriteString(StubDisplay + "\n"); err != nil {
			os.Exit(1)
		}
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM)
	<-stop
	os.Exit(0)
}

func runStubBus() {
	if !slices.Contains(os.Args, "--print-address=3") {
		os.Exit(1)
	}
	if path := os.Getenv(BusPIDEnv); path != "" {
		if err := writeFile(path, strconv.Itoa(os.Getpid())); err != nil {
			os.Exit(1)
		}
	}
	if _, err := os.NewFile(uintptr(busFD), "busfd").WriteString(StubBusAddress + "\n"); err != nil {
		os.Exit(1)
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM)
	<-stop
	os.Exit(0)
}

func answerXTools() {
	switch {
	case slices.Contains(os.Args, "_NET_SUPPORTING_WM_CHECK"):
		fmt.Println("_NET_SUPPORTING_WM_CHECK(WINDOW): window id # 0x400001")
		os.Exit(0)
	case slices.Contains(os.Args, "_NET_CLIENT_LIST"):
		fmt.Println("_NET_CLIENT_LIST(WINDOW): window id # 0x400003")
		os.Exit(0)
	case slices.Contains(os.Args, "WM_CLASS"):
		fmt.Println(`WM_CLASS(STRING) = "Crowbar", "Crowbar"`)
		os.Exit(0)
	case slices.Contains(os.Args, "-silent"):
		if _, err := os.Stdout.Write(stubXWD()); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
}

func stubXWD() []byte {
	raw, err := hex.DecodeString(stubXWDHex)
	if err != nil {
		os.Exit(1)
	}
	return raw
}

func runStubShell() {
	socket := os.Getenv("CROWBAR_DRIVER_SOCKET")
	if err := appendLine(StartsFile, "DISPLAY="+os.Getenv("DISPLAY")+" BUS="+os.Getenv("DBUS_SESSION_BUS_ADDRESS")); err != nil {
		os.Exit(1)
	}
	if err := appendLine(EnvFile, strings.Join(os.Environ(), "\n")); err != nil {
		os.Exit(1)
	}
	if leave := os.Getenv(OrphanEnv); leave != "" {
		leaveOrphan(leave)
	}
	if err := removeFile(socket); err != nil && !errors.Is(err, os.ErrNotExist) {
		os.Exit(1)
	}
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "unix", socket)
	if err != nil {
		os.Exit(1)
	}
	for {
		connection, err := listener.Accept()
		if err != nil {
			os.Exit(1)
		}
		go serveStub(connection)
	}
}

func leaveOrphan(
	leave string,
) {
	self, err := os.Executable()
	if err != nil {
		os.Exit(1)
	}
	if _, err := os.StartProcess(self, []string{self}, &os.ProcAttr{
		Env: []string{StubEnv + "=" + StubHang, reap.EnvReapTag + "=" + os.Getenv(reap.EnvReapTag)},
		Sys: &syscall.SysProcAttr{Setsid: true},
	}); err != nil {
		os.Exit(1)
	}
	if leave == OrphanAbort {
		os.Exit(1)
	}
}

func serveStub(
	connection net.Conn,
) {
	scanner := bufio.NewScanner(connection)
	for scanner.Scan() {
		if err := appendLine(OpsFile, scanner.Text()); err != nil {
			os.Exit(1)
		}
		var request map[string]any
		if json.Unmarshal(scanner.Bytes(), &request) != nil {
			os.Exit(1)
		}
		if _, err := connection.Write([]byte(stubReply(request) + "\n")); err != nil {
			os.Exit(1)
		}
		if request["op"] == "quit" {
			os.Exit(0)
		}
	}
}

func stubReply(
	request map[string]any,
) string {
	id := request["id"]
	switch request["op"] {
	case "pane.query":
		return fmt.Sprintf(`{"id":%v,"status":"elements","elements":[{"name":"Send"}]}`, id)
	case "keys":
		if request["chord"] == "bad" {
			return fmt.Sprintf(`{"id":%v,"status":"error","message":"not a key chord"}`, id)
		}
	}
	return fmt.Sprintf(`{"id":%v,"status":"ok"}`, id)
}

func appendLine(
	name string,
	line string,
) (
	err error,
) {
	root, err := os.OpenRoot(os.Getenv("HOME"))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	file, err := root.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_APPEND, logMode)
	if err != nil {
		return err
	}
	_, writeErr := file.WriteString(line + "\n")
	return errors.Join(writeErr, file.Close())
}

func writeFile(
	path string,
	content string,
) (
	err error,
) {
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	return root.WriteFile(filepath.Base(path), []byte(content), logMode)
}

func removeFile(
	path string,
) (
	err error,
) {
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	return root.Remove(filepath.Base(path))
}
