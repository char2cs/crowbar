package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

var errDescriptorBlocked = errors.New("descriptor check failed")

func newDescriptorCmd() (
	cmd *cobra.Command,
) {
	cmd = &cobra.Command{
		Use:          "descriptor",
		Short:        "Validate and test provider descriptors",
		SilenceUsage: true,
	}
	cmd.AddCommand(newDescriptorValidateCmd(), newDescriptorTestCmd())
	return cmd
}

func newDescriptorValidateCmd() (
	cmd *cobra.Command,
) {
	var f descriptorFlags
	cmd = &cobra.Command{
		Use:   "validate [file.yaml ...]",
		Short: "Check descriptors against every static rule (all installed ones when no file is given)",
		RunE: func(
			c *cobra.Command,
			files []string,
		) error {
			return f.validate(c, files)
		},
	}
	cmd.Flags().BoolVar(&f.asJSON, "json", false, "print JSON")
	return cmd
}

func newDescriptorTestCmd() (
	cmd *cobra.Command,
) {
	var f descriptorFlags
	cmd = &cobra.Command{
		Use:   "test <provider-id|file.yaml>",
		Short: "Run a descriptor against its real CLI (--live); without --live, validate only",
		Args:  cobra.ExactArgs(1),
		RunE: func(
			c *cobra.Command,
			args []string,
		) error {
			return f.test(c, args[0])
		},
	}
	cmd.Flags().BoolVar(&f.asJSON, "json", false, "print JSON")
	cmd.Flags().BoolVar(&f.isLive, "live", false, "spawn the real CLI: binary, version, flags, TUI boot, hooks, resume, api serve")
	cmd.Flags().BoolVar(&f.opts.Turn, "turn", false, "with --live, run one real model turn (one billed request)")
	cmd.Flags().StringVar(&f.opts.Cwd, "cwd", "", "with --live, boot the CLI here instead of a fresh temporary directory")
	return cmd
}

func (f *descriptorFlags) validate(
	c *cobra.Command,
	files []string,
) error {
	reports, err := validateTargets(files)
	if err != nil {
		return err
	}
	return f.printReports(c, reports)
}

func (f *descriptorFlags) test(
	c *cobra.Command,
	target string,
) error {
	raw, err := descriptorBytes(target)
	if err != nil {
		return err
	}
	registry, err := newRegistry()
	if err != nil {
		return err
	}
	if !f.isLive {
		return f.printReports(c, []descriptor.Report{registry.Report(raw)})
	}
	ctx, cancel := signal.NotifyContext(c.Context(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	rep := registry.Conform(ctx, agent.NewRuntimeFactory(), raw, f.opts)
	if f.asJSON {
		return printLiveJSON(c.OutOrStdout(), rep)
	}
	return printLiveText(c.OutOrStdout(), rep)
}

func (f *descriptorFlags) printReports(
	c *cobra.Command,
	reports []descriptor.Report,
) error {
	if f.asJSON {
		return printReportsJSON(c.OutOrStdout(), reports)
	}
	return printReportsText(c.OutOrStdout(), reports)
}

func descriptorBytes(
	target string,
) (
	[]byte,
	error,
) {
	if strings.HasSuffix(target, ".yaml") || strings.ContainsRune(target, os.PathSeparator) {
		raw, err := os.ReadFile(filepath.Clean(target))
		if err != nil {
			return nil, fmt.Errorf("descriptor: %w", err)
		}
		return raw, nil
	}
	registry, err := newRegistry()
	if err != nil {
		return nil, err
	}
	sources, err := registry.Sources()
	if err != nil {
		return nil, fmt.Errorf("descriptor: %w", err)
	}
	for _, src := range sources {
		if src.ID == target {
			return src.Raw, nil
		}
	}
	return nil, fmt.Errorf("descriptor: no provider %q", target)
}

func newRegistry() (
	*descriptor.Registry,
	error,
) {
	h, err := home.Resolve()
	if err != nil {
		return nil, fmt.Errorf("descriptor: %w", err)
	}
	return descriptor.New(h.Root()), nil
}

func validateTargets(
	files []string,
) (
	out []descriptor.Report,
	err error,
) {
	registry, err := newRegistry()
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return registry.ValidateAll()
	}
	out = make([]descriptor.Report, 0, len(files))
	for _, f := range files {
		raw, rawErr := descriptorBytes(f)
		if rawErr != nil {
			return nil, rawErr
		}
		rep := registry.Report(raw)
		rep.Source = f
		out = append(out, rep)
	}
	return out, nil
}

func printReportsJSON(
	w io.Writer,
	reports []descriptor.Report,
) error {
	if err := encodeJSON(w, reports); err != nil {
		return err
	}
	return blockedUnless(reportList(reports))
}

func printReportsText(
	w io.Writer,
	reports []descriptor.Report,
) error {
	out := &stickyWriter{w: w}
	for _, r := range reports {
		out.report(r)
	}
	if out.err != nil {
		return fmt.Errorf("descriptor: %w", out.err)
	}
	return blockedUnless(reportList(reports))
}

func printLiveJSON(
	w io.Writer,
	rep descriptor.LiveReport,
) error {
	if err := encodeJSON(w, rep); err != nil {
		return err
	}
	return blockedUnless(rep)
}

func printLiveText(
	w io.Writer,
	rep descriptor.LiveReport,
) error {
	out := &stickyWriter{w: w}
	out.report(rep.Report)
	out.steps(rep)
	if out.err != nil {
		return fmt.Errorf("descriptor: %w", out.err)
	}
	return blockedUnless(rep)
}

func blockedUnless(
	r okReporter,
) error {
	if r.OK() {
		return nil
	}
	return errDescriptorBlocked
}

func encodeJSON(
	w io.Writer,
	v any,
) error {
	if err := json.NewEncoder(w).Encode(v); err != nil {
		return fmt.Errorf("descriptor: %w", err)
	}
	return nil
}
