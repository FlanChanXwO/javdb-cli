// Package web wires the optional local Web UI command into the CLI.
package web

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/FlanChanXwO/javdb-cli/internal/environment"
	"github.com/FlanChanXwO/javdb-cli/internal/i18n"
	"github.com/FlanChanXwO/javdb-cli/internal/session"
	webserver "github.com/FlanChanXwO/javdb-cli/internal/web"
)

const defaultAddr = "127.0.0.1:8765"

// New builds the `javdb web` command. It listens on loopback by default so the
// local API is not exposed to the network unless the user opts in explicitly.
func New(options *session.Options, streams *environment.Streams) *cobra.Command {
	var addr string
	cmd := &cobra.Command{
		Use:   "web",
		Short: i18n.T("command.web"),
		Long:  i18n.T("command.web_long"),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := session.NewWithDefaultToken(options)
			if err != nil {
				return err
			}
			server, err := webserver.New(client, options)
			if err != nil {
				return err
			}
			fmt.Fprintf(streams.Out, "JavDB Web UI: http://%s\n", addr)
			if client.Token() == "" {
				fmt.Fprintln(streams.Err, "Note: not logged in. Login with `javdb auth login` for personal data; public search/magnets still work.")
			}
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			return server.Run(ctx, addr)
		},
	}
	cmd.Flags().StringVar(&addr, "addr", defaultAddr, i18n.T("command.web_addr"))
	return cmd
}
