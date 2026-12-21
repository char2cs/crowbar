package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/spec"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit"
)

const (
	flagSetName      = "witbind"
	flagWit          = "wit"
	flagOut          = "out"
	flagPackage      = "pkg"
	flagImport       = "import"
	flagWorld        = "world"
	defaultWorld     = "crowbar:extension/extension"
	usageWit         = "directory of the WIT package to bind"
	usageOut         = "directory the generated Go files are written to"
	usagePackage     = "Go package name of the generated files"
	usageImport      = "Go import path of the output directory"
	usageWorld       = "world to generate bindings for"
	missingFlag      = "-%s is required"
	unexpectedArgs   = "unexpected arguments: %v"
	parseFailure     = "parse arguments: %w"
	resolveFailure   = "resolve %s: %w"
	loadFailure      = "load %s: %w"
	generateFailure  = "generate %s: %w"
	createDirFailure = "create %s: %w"
	writeFailure     = "write %s: %w"
	outputDirMode    = 0o755
	outputFileMode   = 0o644
)

func run(
	args []string,
	stderr io.Writer,
) error {
	witDir, out, options, err := parseArgs(args, stderr)
	if err != nil {
		return err
	}
	files, err := bind(witDir, options)
	if err != nil {
		return err
	}
	return writeOutput(out, files)
}

func parseArgs(
	args []string,
	stderr io.Writer,
) (
	witDir string,
	out string,
	options spec.Options,
	err error,
) {
	set := flag.NewFlagSet(flagSetName, flag.ContinueOnError)
	set.SetOutput(stderr)
	set.StringVar(&witDir, flagWit, "", usageWit)
	set.StringVar(&out, flagOut, "", usageOut)
	set.StringVar(&options.Package, flagPackage, "", usagePackage)
	set.StringVar(&options.Import, flagImport, "", usageImport)
	set.StringVar(&options.World, flagWorld, defaultWorld, usageWorld)
	if err = set.Parse(args); err != nil {
		return "", "", spec.Options{}, fmt.Errorf(parseFailure, err)
	}
	if set.NArg() > 0 {
		return "", "", spec.Options{}, fmt.Errorf(unexpectedArgs, set.Args())
	}
	if missing := missingFlagName(witDir, out, options); missing != "" {
		return "", "", spec.Options{}, fmt.Errorf(missingFlag, missing)
	}
	return witDir, out, options, nil
}

func missingFlagName(
	witDir string,
	out string,
	options spec.Options,
) string {
	switch {
	case witDir == "":
		return flagWit
	case out == "":
		return flagOut
	case options.Package == "":
		return flagPackage
	case options.Import == "":
		return flagImport
	}
	return ""
}

func bind(
	witDir string,
	options spec.Options,
) (
	files []spec.File,
	err error,
) {
	dir, err := filepath.Abs(witDir)
	if err != nil {
		return nil, fmt.Errorf(resolveFailure, witDir, err)
	}
	loaded, err := wit.Load(os.DirFS(filepath.Dir(dir)), filepath.Base(dir))
	if err != nil {
		return nil, fmt.Errorf(loadFailure, witDir, err)
	}
	files, err = gen.Generate(loaded, options)
	if err != nil {
		return nil, fmt.Errorf(generateFailure, options.World, err)
	}
	return files, nil
}

func writeOutput(
	dir string,
	files []spec.File,
) error {
	for _, file := range files {
		target := filepath.Join(dir, file.Name)
		if err := os.MkdirAll(filepath.Dir(target), outputDirMode); err != nil {
			return fmt.Errorf(createDirFailure, filepath.Dir(target), err)
		}
		if err := os.WriteFile(target, file.Content, outputFileMode); err != nil {
			return fmt.Errorf(writeFailure, target, err)
		}
	}
	return nil
}
