package double

import (
	"context"
	"fmt"
	"os"
	"runtime"

	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/desktop"
)

func RunBusOwner() {
	runtime.LockOSThread()
	if err := os.Setenv(StubEnv, ""); err != nil {
		os.Exit(1)
	}
	bus, err := desktop.StartBus(context.Background(), os.Args[0], os.Environ())
	if err != nil {
		os.Exit(1)
	}
	fmt.Println(bus.Address())
	testkit.Block()
}
