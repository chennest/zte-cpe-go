package cmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/1zun4/zte-cpe-go/pkg/g5ts"
	"github.com/spf13/cobra"
)

func newADBGroupCommand() *cobra.Command {
	group := newGroupCommand("adb", "Enable, disable or check persistent adb root access")
	group.AddCommand(
		groupWriteAction("enable", "Enable persistent root access over adb (TCP 5555, survives reboot)", cobra.NoArgs,
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, _ []string) error {
				return client.EnableADB(ctx)
			}),
		groupWriteAction("disable", "Disable persistent adb access and restore the loopback default", cobra.NoArgs,
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, _ []string) error {
				return client.DisableADB(ctx)
			}),
		groupReadAction("status", "Show adb access status", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.ADBStatus(ctx)
		}),
	)
	return group
}

func newShellGroupCommand() *cobra.Command {
	group := newGroupCommand("shell [command...]", "Run a root shell command, or open an interactive shell")
	group.Args = cobra.ArbitraryArgs
	// Everything after shell belongs to the remote command, including hyphens.
	// Connection flags therefore go before this positional command (or in ZTE_*).
	group.DisableFlagParsing = true
	group.RunE = func(cmd *cobra.Command, args []string) error {
		return groupWithG5TS(cmd, func(ctx context.Context, client *g5ts.G5tsClient) error {
			if len(args) != 0 {
				output, err := client.Shell(ctx, strings.Join(args, " "))
				if err != nil {
					return err
				}
				if _, err := fmt.Fprint(cmd.OutOrStdout(), output); err != nil {
					return err
				}
				if output != "" && !strings.HasSuffix(output, "\n") {
					_, err = fmt.Fprintln(cmd.OutOrStdout())
					return err
				}
				return nil
			}

			stream, err := client.ShellStream(ctx)
			if err != nil {
				return err
			}
			defer stream.Close()
			stop := context.AfterFunc(ctx, func() { _ = stream.Close() })
			defer stop()

			inputDone := make(chan struct{})
			go func() {
				_, _ = io.Copy(stream, os.Stdin)
				if writer, ok := stream.(interface{ CloseWrite() error }); ok {
					_ = writer.CloseWrite()
				}
				close(inputDone)
			}()
			_, copyErr := io.Copy(cmd.OutOrStdout(), stream)
			_ = stream.Close()
			select {
			case <-inputDone:
			default:
			}
			return copyErr
		})
	}
	return group
}
