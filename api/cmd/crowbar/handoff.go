package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/char2cs/crowbar/api/cmd/crowbar/client"

	"github.com/spf13/cobra"

	"github.com/char2cs/crowbar/api/internal/core/ipc"
)

func newHandoffCmd() (cmd *cobra.Command) {
	cmd = &cobra.Command{
		Use:   "handoff",
		Short: "Inspect an agentic chat's handed-off context",
	}
	cmd.AddCommand(newHandoffDumpCmd())
	return cmd
}

func newHandoffDumpCmd() (cmd *cobra.Command) {
	var space, home, host string
	cmd = &cobra.Command{
		Use:   "dump <chatId>",
		Short: "Print a chat's assembled handoff to stdout",
		Args:  cobra.ExactArgs(1),
		RunE: func(
			_ *cobra.Command,
			args []string,
		) error {
			if err := client.ApplyHomeOverride(home); err != nil {
				return err
			}
			return runHandoffDump(args[0], space, host, os.Stdout)
		},
	}
	client.BindScopeFlags(cmd, &space, &home, &host)
	return cmd
}

func runHandoffDump(
	chatID string,
	space string,
	host string,
	out io.Writer,
) error {
	daemon, err := ipc.NewClient(host)
	if err != nil {
		return err
	}
	status, body, err := daemon.Get(context.Background(), client.SpaceThreadPath(space, "/"+chatID+"/handoff"))
	if err != nil {
		return err
	}
	var envelope struct {
		Success bool   `json:"success"`
		Error   string `json:"error"`
		Data    struct {
			Handoff string `json:"handoff"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return fmt.Errorf("handoff: decode response (status %d): %w", status, err)
	}
	if !envelope.Success {
		return fmt.Errorf("handoff: %s", envelope.Error)
	}
	_, err = fmt.Fprint(out, envelope.Data.Handoff)
	return err
}
