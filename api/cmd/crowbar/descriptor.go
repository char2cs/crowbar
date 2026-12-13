package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

var errDescriptorBlocked = errors.New("descriptor check failed")

func newDescriptorCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:          "descriptor",
		Short:        "Validate and test provider descriptors",
		SilenceUsage: true,
	}
	cmd.AddCommand(newDescriptorValidateCmd(), newDescriptorTestCmd())
	return cmd
}

func newDescriptorValidateCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "validate [file.yaml ...]",
		Short: "Check descriptors against every static rule (all installed ones when no file is given)",
		RunE: func(c *cobra.Command, files []string) error {
			reports, err := validateTargets(files)
			if err != nil {
				return err
			}
			return printReports(c.OutOrStdout(), reports, asJSON)
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print JSON")
	return cmd
}

func newDescriptorTestCmd() *cobra.Command {
	var (
		asJSON, isLive bool
		opts           descriptor.LiveOptions
	)
	cmd := &cobra.Command{
		Use:   "test <provider-id|file.yaml>",
		Short: "Run a descriptor against its real CLI (--live); without --live, validate only",
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			raw, err := descriptorBytes(args[0])
			if err != nil {
				return err
			}
			registry, err := newRegistry()
			if err != nil {
				return err
			}
			if !isLive {
				return printReports(c.OutOrStdout(), []descriptor.Report{registry.Report(raw)}, asJSON)
			}
			ctx, cancel := signal.NotifyContext(c.Context(), os.Interrupt, syscall.SIGTERM)
			defer cancel()
			rep := registry.Conform(ctx, agent.NewRuntimeFactory(), raw, opts)
			return printLive(c.OutOrStdout(), rep, asJSON)
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print JSON")
	cmd.Flags().BoolVar(&isLive, "live", false, "spawn the real CLI: binary, version, flags, TUI boot, hooks, resume, api serve")
	cmd.Flags().BoolVar(&opts.Turn, "turn", false, "with --live, run one real model turn (one billed request)")
	cmd.Flags().StringVar(&opts.Cwd, "cwd", "", "with --live, boot the CLI here instead of a fresh temporary directory")
	return cmd
}

func descriptorBytes(target string) ([]byte, error) {
	if strings.HasSuffix(target, ".yaml") || strings.ContainsRune(target, os.PathSeparator) {
		raw, err := os.ReadFile(target)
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

func newRegistry() (*descriptor.Registry, error) {
	h, err := home.Resolve()
	if err != nil {
		return nil, fmt.Errorf("descriptor: %w", err)
	}
	return descriptor.New(h.Root()), nil
}

func validateTargets(files []string) ([]descriptor.Report, error) {
	registry, err := newRegistry()
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return registry.ValidateAll()
	}
	out := make([]descriptor.Report, 0, len(files))
	for _, f := range files {
		raw, err := descriptorBytes(f)
		if err != nil {
			return nil, err
		}
		rep := registry.Report(raw)
		rep.Source = f
		out = append(out, rep)
	}
	return out, nil
}

func printReports(w io.Writer, reports []descriptor.Report, asJSON bool) error {
	ok := true
	for _, r := range reports {
		ok = ok && r.OK()
	}
	if err := emit(w, reports, asJSON, func() error {
		out := &stickyWriter{w: w}
		for _, r := range reports {
			out.report(r)
		}
		return out.err
	}); err != nil {
		return err
	}
	if !ok {
		return errDescriptorBlocked
	}
	return nil
}

func emit(w io.Writer, v any, asJSON bool, text func() error) error {
	if !asJSON {
		if err := text(); err != nil {
			return fmt.Errorf("descriptor: %w", err)
		}
		return nil
	}
	if err := json.NewEncoder(w).Encode(v); err != nil {
		return fmt.Errorf("descriptor: %w", err)
	}
	return nil
}

type stickyWriter struct {
	w   io.Writer
	err error
}

func (s *stickyWriter) printf(format string, a ...any) {
	if s.err == nil {
		_, s.err = fmt.Fprintf(s.w, format, a...)
	}
}

func (s *stickyWriter) report(r descriptor.Report) {
	status := "ok"
	if !r.OK() {
		status = "BLOCKED"
	}
	where := "shipped"
	if r.Source != "" {
		where = r.Source
	}
	s.printf("%s (%s): %s\n", r.ID, where, status)
	for _, f := range r.Findings {
		s.printf("  %s %s at %s (line %d): %s\n", f.Severity, f.Rule, f.Path, f.Line, f.Message)
		if f.Hint != "" {
			s.printf("      hint: %s\n", f.Hint)
		}
	}
}

func printLive(w io.Writer, rep descriptor.LiveReport, asJSON bool) error {
	if err := emit(w, rep, asJSON, func() error {
		out := &stickyWriter{w: w}
		out.report(rep.Report)
		for _, s := range rep.Steps {
			out.printf("  %-4s %-15s %6.1fs  %s\n", s.Status, s.Name, s.Elapsed.Seconds(), s.Detail)
		}
		return out.err
	}); err != nil {
		return err
	}
	if !rep.OK() {
		return errDescriptorBlocked
	}
	return nil
}
