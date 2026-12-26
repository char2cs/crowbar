package crowbar

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func Main(
	m *testing.M,
) {
	if os.Getenv(casesEnv) != "" {
		flag.Parse()
		os.Exit(runCases(flag.Args()))
	}
	if err := os.Setenv(dispatchEnv, "1"); err != nil {
		os.Exit(1)
	}
	if len(os.Args) > 1 && os.Args[1] == fakeServeArg {
		os.Exit(serve())
	}
	if len(os.Args) > 1 && os.Args[1] == fakeExtArg {
		os.Exit(runExt(os.Args[2:]))
	}
	os.Exit(runWithCasesScript(m))
}

func runWithCasesScript(
	m *testing.M,
) int {
	flag.String(FlagExtension, "", "extension package to run the delivery gate against")
	flag.String(flagCrowbar, "", "crowbar binary to run the delivery gate with")
	flag.String(FlagSubject, "", "JSON file with the seed, inputs, update and migrate of the subject")
	flag.Parse()
	if flag.Lookup(FlagExtension).Value.String() != "" && flag.Set("test.run", packageTestPattern) != nil {
		return 1
	}
	dir, err := os.MkdirTemp("", "ek")
	if err != nil {
		return 1
	}
	defer func() { logFailure(os.RemoveAll(dir)) }()
	self, err := os.Executable()
	if err != nil {
		return 1
	}
	script := filepath.Join(dir, "crowbar")
	body := fmt.Sprintf("#!/bin/sh\n%s GOCOVERDIR=%q TMPDIR=%q %s=1 %s=\"$(cat \"$%s/%s\")\" exec %q -test.run='^TestFakeCases$' \"$@\"\n", PromptExit, flag.Lookup("test.gocoverdir").Value.String(), os.TempDir(), casesEnv, casesModeEnv, HomeEnvName, casesModeFile, self)
	if os.WriteFile(script, []byte(body), scriptMode) != nil || os.Setenv(casesScriptEnv, script) != nil {
		return 1
	}
	return m.Run()
}
