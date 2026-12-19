package double

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"syscall"
)

func Dispatch() {
	switch stubMode() {
	case StubShell:
		runStubShell()
	case StubXvfb:
		runStubXvfb()
	case StubBus:
		runStubBus()
	case StubHang:
		select {}
	case StubOwner:
		RunBusOwner()
	}
}

func stubMode() string {
	if os.Getenv(StubEnv) != StubHang && slices.Contains(os.Args, "--print-address=3") {
		return StubBus
	}
	return os.Getenv(StubEnv)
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
		if err := os.WriteFile(path, []byte(strconv.Itoa(os.Getpid())), 0o600); err != nil {
			os.Exit(1)
		}
	}
	if _, err := os.NewFile(uintptr(3), "busfd").WriteString(StubBusAddress + "\n"); err != nil {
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
	case slices.Contains(os.Args, "-silent"):
		if _, err := os.Stdout.Write(stubXWD()); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
}

func stubXWD() []byte {
	const words = 25
	header := make([]byte, words*4)
	fields := map[int]uint32{
		0: 100, 1: 7, 2: 2, 3: 24, 4: 2, 5: 1, 8: 32, 10: 32, 11: 32, 12: 8, 13: 4,
		14: 0xff0000, 15: 0xff00, 16: 0xff, 17: 8, 18: 256, 20: 2, 21: 1,
	}
	for index, value := range fields {
		binary.BigEndian.PutUint32(header[index*4:], value)
	}
	return append(header, 0x30, 0x20, 0x10, 0, 0xc0, 0xb0, 0xa0, 0)
}

func runStubShell() {
	socket := os.Getenv("CROWBAR_DRIVER_SOCKET")
	if err := appendLine(StartsFile, "DISPLAY="+os.Getenv("DISPLAY")+" BUS="+os.Getenv("DBUS_SESSION_BUS_ADDRESS")); err != nil {
		os.Exit(1)
	}
	if err := os.Remove(socket); err != nil && !os.IsNotExist(err) {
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
) error {
	file, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	_, writeErr := file.WriteString(line + "\n")
	if closeErr := file.Close(); closeErr != nil {
		return closeErr
	}
	return writeErr
}
