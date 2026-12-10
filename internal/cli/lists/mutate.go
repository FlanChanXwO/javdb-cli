package lists

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/FlanChanXwO/javdb-cli/internal/environment"
	"github.com/FlanChanXwO/javdb-cli/internal/i18n"
	"github.com/FlanChanXwO/javdb-cli/internal/record"
	"github.com/FlanChanXwO/javdb-cli/internal/session"
)

// NewAdd builds the lists add command.
func NewAdd(options *session.Options, streams *environment.Streams) *cobra.Command {
	return newMovieActionCommand(options, streams, "add", "command.lists_add", "added",
		func(c *session.Client, ctx context.Context, listID, movieID string) error {
			return c.AddToList(ctx, listID, movieID)
		})
}

// NewRemove builds the lists remove command.
func NewRemove(options *session.Options, streams *environment.Streams) *cobra.Command {
	return newMovieActionCommand(options, streams, "remove", "command.lists_remove", "removed",
		func(c *session.Client, ctx context.Context, listID, movieID string) error {
			return c.RemoveFromList(ctx, listID, movieID)
		})
}

func newMovieActionCommand(
	options *session.Options,
	streams *environment.Streams,
	use, shortKey, verb string,
	mutate func(*session.Client, context.Context, string, string) error,
) *cobra.Command {
	var listRef string
	var isID bool
	var asJSON, asNDJSON bool
	runOne := func(c *session.Client, ctx context.Context, movieRef string, useMovieID bool) (string, string, error) {
		lid, err := resolveUserListID(ctx, c, listRef)
		if err != nil {
			return "", "", err
		}
		mid := movieRef
		if !useMovieID {
			mid, err = c.ResolveMovieID(ctx, movieRef)
			if err != nil {
				return "", "", err
			}
		}
		if err := mutate(c, ctx, lid, mid); err != nil {
			return "", "", err
		}
		return lid, mid, nil
	}
	runner := &record.BatchRunner{
		Name:  "lists " + use,
		Kinds: []record.Kind{record.KindMovie},
		ClientFactory: func() (*session.Client, error) {
			return session.NewRequired(options)
		},
		RunOne: func(c *session.Client, ctx context.Context, input record.Envelope) (record.Envelope, error) {
			ref := record.ConsumerRef(input)
			lid, mid, err := runOne(c, ctx, ref, input.ID != "" || isID)
			if err != nil {
				return record.Envelope{}, err
			}
			return record.New(record.KindMovie, input.Ref, mid).WithData(map[string]any{
				"list_id":  lid,
				"movie_id": mid,
				"action":   verb,
			}), nil
		},
		Legacy: func(args []string) error {
			return session.WithRequiredAuth(options, streams.Err, func(c *session.Client) error {
				lid, mid, err := runOne(c, context.Background(), args[0], isID)
				if err != nil {
					return err
				}
				_, err = fmt.Fprintf(streams.Out, "%s\t%s\t%s\n", verb, lid, mid)
				return err
			})
		},
	}
	cmd := &cobra.Command{
		Use:   use + " NUMBER",
		Short: i18n.T(shortKey),
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(listRef) == "" {
				return i18n.Errorf("lists.list_required")
			}
			return runner.Execute(streams, args, asNDJSON, asJSON)
		},
	}
	cmd.Flags().StringVarP(&listRef, "list", "l", "", i18n.T("flag.list_ref"))
	cmd.Flags().BoolVarP(&isID, "id", "i", false, i18n.T("flag.movie_id"))
	cmd.Flags().BoolVar(&asJSON, "json", false, i18n.T("flag.json"))
	cmd.Flags().BoolVar(&asNDJSON, "ndjson", false, i18n.T("flag.ndjson"))
	return cmd
}

// resolveUserListID 将用户片单的 ID 或唯一名称解析为片单 ID。
func resolveUserListID(ctx context.Context, c *session.Client, ref string) (string, error) {
	want := strings.TrimSpace(ref)
	if want == "" {
		return "", i18n.Errorf("lists.list_required")
	}
	var matchedByName string
	for page := 1; page <= 20; page++ {
		res, err := c.MyLists(ctx, page, 100, "created")
		if err != nil {
			return "", err
		}
		items := res.Named("lists")
		if len(items) == 0 {
			break
		}
		for _, item := range items {
			id := display(item["id"])
			if id == "" {
				continue
			}
			if id == want {
				return id, nil
			}
			if strings.EqualFold(display(item["name"]), want) {
				if matchedByName != "" && matchedByName != id {
					return "", i18n.Errorf("lists.ambiguous_name", want)
				}
				matchedByName = id
			}
		}
		if len(items) < 100 {
			break
		}
	}
	if matchedByName != "" {
		return matchedByName, nil
	}
	return "", i18n.Errorf("lists.not_found", want)
}
