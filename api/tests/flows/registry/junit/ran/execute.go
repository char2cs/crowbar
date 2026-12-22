package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/registry/junit"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

const (
	exitClean    = 0
	exitFailure  = 1
	journeyComma = ","
)

var errUsage = errors.New("ran: -report, -surface and -journeys are required")

func execute(
	args []string,
	stderr io.Writer,
) int {
	err := checkReport(args, stderr)
	if err == nil {
		return exitClean
	}
	if _, writeErr := fmt.Fprintln(stderr, err); writeErr != nil {
		return exitFailure
	}
	return exitFailure
}

func checkReport(
	args []string,
	stderr io.Writer,
) (
	err error,
) {
	flags := flag.NewFlagSet("ran", flag.ContinueOnError)
	flags.SetOutput(stderr)
	report := flags.String("report", "", "junit report of the run")
	surface := flags.String("surface", "", "surface every journey must have run on")
	journeys := flags.String("journeys", "", "comma separated journey ids")
	if err = flags.Parse(args); err != nil {
		return fmt.Errorf("ran: %w", err)
	}
	incomplete := slices.Contains([]string{*report, *surface, *journeys}, "")
	if incomplete {
		return errUsage
	}
	file, err := os.Open(filepath.Clean(*report))
	if err != nil {
		return fmt.Errorf("ran: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	var wanted []kind.ID
	for _, id := range strings.Split(*journeys, journeyComma) {
		wanted = append(wanted, kind.ID(id))
	}
	return junit.RequireRan(file, kind.Surface(*surface), wanted)
}
