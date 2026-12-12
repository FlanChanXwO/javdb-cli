package lists

import (
	"context"
	"fmt"
	sdklist "github.com/FlanChanXwO/javdb-cli/sdk/list"
	"io"
	"log/slog"

	"github.com/spf13/cobra"

	"github.com/FlanChanXwO/javdb-cli/internal/environment"
	"github.com/FlanChanXwO/javdb-cli/internal/i18n"
	"github.com/FlanChanXwO/javdb-cli/internal/record"
	"github.com/FlanChanXwO/javdb-cli/internal/session"
)

// NewSimple 构造 lists simple 子命令。
func NewSimple(options *session.Options, streams *environment.Streams) *cobra.Command {
	var isID bool
	var asJSON, asNDJSON bool
	runOne := func(c *session.Client, ctx context.Context, ref string, useID bool) (string, []sdklist.Membership, error) {
		mid := ref
		var err error
		if !useID {
			mid, err = c.ResolveMovieID(ctx, ref)
			if err != nil {
				return "", nil, err
			}
		}
		items, err := c.SimpleLists(ctx, mid)
		if err != nil {
			return "", nil, err
		}
		return mid, items, nil
	}
	var runner *record.BatchRunner
	runner = &record.BatchRunner{
		Name:                     "lists simple",
		LegacyJSON:               true,
		RouteTextThroughPipeline: true,
		Kinds:                    []record.Kind{record.KindMovie},
		ClientFactory: func() (*session.Client, error) {
			return session.NewRequired(options)
		},
		RenderText: func(w io.Writer, envelope record.Envelope) error {
			_, err := fmt.Fprintln(w, envelope.ID)
			return err
		},
		RunMany: func(c *session.Client, ctx context.Context, input record.Envelope) ([]record.Envelope, error) {
			ref := record.ConsumerRef(input)
			mid, items, err := runOne(c, ctx, ref, input.ID != "" || isID)
			if err != nil {
				return nil, err
			}
			envelopes := make([]record.Envelope, 0, len(items))
			for _, item := range items {
				if item.ListID == "" {
					return nil, fmt.Errorf("list has no id")
				}
				label := item.Name
				if label == "" {
					label = item.ListID
				}
				envelopes = append(envelopes, record.New(record.KindList, label, item.ListID).WithData(map[string]any{
					"movie_id":  mid,
					"list":      item,
					"has_movie": item.HasMovie,
				}))
			}
			return envelopes, nil
		},
		Legacy: func(args []string) error {
			return session.WithRequiredAuth(options, streams.Err, func(c *session.Client) error {
				ctx := runnerContext(runner)
				mid, items, err := runOne(c, ctx, args[0], isID)
				if err != nil {
					return err
				}
				if asJSON {
					return writeJSON(streams.Out, map[string]any{"movie_id": mid, "lists": items})
				}
				if len(items) == 0 {
					_, err := fmt.Fprintln(streams.Diagnostics(slog.LevelInfo), i18n.T("result.empty"))
					return err
				}
				for _, item := range items {
					if _, err := fmt.Fprintf(streams.Out, "%s\t%s\t%t\t%d\t%s\n",
						item.ListID, item.Name, item.HasMovie, item.MovieCount, item.Privacy); err != nil {
						return err
					}
				}
				return nil
			})
		},
	}
	cmd := &cobra.Command{
		Use:   "simple NUMBER",
		Short: i18n.T("command.lists_simple"),
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			runner.Context = cmd.Context()
			return runner.Execute(streams, args, asNDJSON, asJSON)
		},
	}
	cmd.Flags().BoolVarP(&isID, "id", "i", false, i18n.T("flag.movie_id"))
	cmd.Flags().BoolVar(&asJSON, "json", false, i18n.T("flag.json"))
	cmd.Flags().BoolVar(&asNDJSON, "ndjson", false, i18n.T("flag.ndjson"))
	return cmd
}

func runnerContext(r *record.BatchRunner) context.Context {
	if r != nil && r.Context != nil {
		return r.Context
	}
	return context.Background()
}
