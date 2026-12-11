// Package model 提供受信模型的安装、用途选择和本机状态命令。
package model

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/FlanChanXwO/javdb-cli/internal/config/paths"
	"github.com/FlanChanXwO/javdb-cli/internal/config/settings"
	"github.com/FlanChanXwO/javdb-cli/internal/environment"
	"github.com/FlanChanXwO/javdb-cli/internal/i18n"
	"github.com/FlanChanXwO/javdb-cli/internal/models"
	"github.com/FlanChanXwO/javdb-cli/internal/session"
	"github.com/spf13/cobra"
)

// New 构造通用模型管理命令；安装与用途选择各自独立。
func New(options *session.Options, streams *environment.Streams) *cobra.Command {
	var asJSON bool
	root := &cobra.Command{Use: "model", Short: i18n.T("command.model")}
	root.PersistentFlags().BoolVar(&asJSON, "json", false, i18n.T("flag.json"))
	root.AddCommand(&cobra.Command{Use: "list", Short: i18n.T("command.model_list"), Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		manager, config, err := session.ModelResources(options)
		if err != nil {
			return err
		}
		defer manager.Close()
		type row struct {
			models.State
			Selected bool `json:"selected"`
		}
		rows := make([]row, 0)
		for _, spec := range models.List() {
			state, err := manager.Inspect(spec.Ref())
			if err != nil {
				return err
			}
			selected := false
			for _, purpose := range spec.Purposes {
				effective, err := models.Selected(config.Models.Use, purpose)
				if err != nil {
					return err
				}
				if effective.Ref() == spec.Ref() {
					selected = true
				}
			}
			rows = append(rows, row{State: state, Selected: selected})
		}
		if asJSON {
			return json.NewEncoder(streams.Out).Encode(rows)
		}
		if streams.OutIsTerminal {
			if _, err := fmt.Fprintln(streams.Out, i18n.T("model.list_header")); err != nil {
				return err
			}
		}
		for _, r := range rows {
			if _, err := fmt.Fprintf(streams.Out, "%s\t%s\t%t\t%t\t%t\t%s\t%s\n", r.Model.Ref(), strings.Join(r.Model.Purposes, ","), r.Installed, r.RuntimeInstalled, r.Selected, r.Path, r.RuntimePath); err != nil {
				return err
			}
		}
		return nil
	}})
	root.AddCommand(&cobra.Command{Use: "install MODEL@REVISION", Short: i18n.T("command.model_install"), Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		if _, err := models.Lookup(args[0]); err != nil {
			return err
		}
		manager, _, err := session.ModelResources(options)
		if err != nil {
			return err
		}
		defer manager.Close()
		if _, err := fmt.Fprintf(streams.Diagnostics(slog.LevelInfo), i18n.T("model.installing"), args[0]); err != nil {
			return err
		}
		state, err := manager.Install(cmd.Context(), args[0])
		if err != nil {
			return err
		}
		if asJSON {
			return json.NewEncoder(streams.Out).Encode(state)
		}
		_, err = fmt.Fprintln(streams.Out, state.Path)
		return err
	}})
	root.AddCommand(&cobra.Command{Use: "use PURPOSE MODEL@REVISION", Short: i18n.T("command.model_use"), Args: cobra.ExactArgs(2), RunE: func(cmd *cobra.Command, args []string) error {
		if _, err := models.ForPurpose(args[0], args[1]); err != nil {
			return err
		}
		path, err := paths.ConfigPath()
		if err != nil {
			return err
		}
		doc, err := settings.LoadDocument(path)
		if err != nil {
			return err
		}
		if err := doc.Set("models.use."+args[0], args[1]); err != nil {
			return err
		}
		if err := doc.Save(path); err != nil {
			return err
		}
		if asJSON {
			return json.NewEncoder(streams.Out).Encode(map[string]string{"purpose": args[0], "model": args[1]})
		}
		_, err = fmt.Fprintf(streams.Out, "%s\t%s\n", args[0], args[1])
		return err
	}})
	root.AddCommand(&cobra.Command{Use: "remove MODEL@REVISION", Short: i18n.T("command.model_remove"), Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		if _, err := models.Lookup(args[0]); err != nil {
			return err
		}
		manager, _, err := session.ModelResources(options)
		if err != nil {
			return err
		}
		defer manager.Close()
		if err := manager.Remove(args[0]); err != nil {
			return err
		}
		if asJSON {
			return json.NewEncoder(streams.Out).Encode(map[string]string{"removed": args[0]})
		}
		_, err = fmt.Fprintln(streams.Out, args[0])
		return err
	}})
	return root
}
