package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const (
	flagSetName      = "witbind"
	flagWit          = "wit"
	flagOut          = "out"
	flagPackage      = "pkg"
	flagWorld        = "world"
	defaultWorld     = "crowbar:extension/extension"
	usageWit         = "directory of the WIT package to bind"
	usageOut         = "directory the generated Go files are written to"
	usagePackage     = "Go package name of the generated files"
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
	wit, out, options, err := parseArgs(args, stderr)
	if err != nil {
		return err
	}
	files, err := bind(wit, options)
	if err != nil {
		return err
	}
	return writeOutput(out, files)
}

func parseArgs(
	args []string,
	stderr io.Writer,
) (
	wit string,
	out string,
	options GenOptions,
	err error,
) {
	set := flag.NewFlagSet(flagSetName, flag.ContinueOnError)
	set.SetOutput(stderr)
	set.StringVar(&wit, flagWit, "", usageWit)
	set.StringVar(&out, flagOut, "", usageOut)
	set.StringVar(&options.Package, flagPackage, "", usagePackage)
	set.StringVar(&options.World, flagWorld, defaultWorld, usageWorld)
	if err = set.Parse(args); err != nil {
		return "", "", GenOptions{}, fmt.Errorf(parseFailure, err)
	}
	if set.NArg() > 0 {
		return "", "", GenOptions{}, fmt.Errorf(unexpectedArgs, set.Args())
	}
	if missing := missingFlagName(wit, out, options.Package); missing != "" {
		return "", "", GenOptions{}, fmt.Errorf(missingFlag, missing)
	}
	return wit, out, options, nil
}

func missingFlagName(
	wit string,
	out string,
	pkg string,
) string {
	switch {
	case wit == "":
		return flagWit
	case out == "":
		return flagOut
	case pkg == "":
		return flagPackage
	}
	return ""
}

func bind(
	wit string,
	options GenOptions,
) (
	files []GenFile,
	err error,
) {
	dir, err := filepath.Abs(wit)
	if err != nil {
		return nil, fmt.Errorf(resolveFailure, wit, err)
	}
	contract, err := LoadWit(os.DirFS(filepath.Dir(dir)), filepath.Base(dir))
	if err != nil {
		return nil, fmt.Errorf(loadFailure, wit, err)
	}
	files, err = Generate(contract, options)
	if err != nil {
		return nil, fmt.Errorf(generateFailure, options.World, err)
	}
	return files, nil
}

func writeOutput(
	dir string,
	files []GenFile,
) error {
	if err := os.MkdirAll(dir, outputDirMode); err != nil {
		return fmt.Errorf(createDirFailure, dir, err)
	}
	for _, file := range files {
		target := filepath.Join(dir, file.Name)
		if err := os.WriteFile(target, file.Content, outputFileMode); err != nil {
			return fmt.Errorf(writeFailure, target, err)
		}
	}
	return nil
}
