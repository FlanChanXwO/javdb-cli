// Package maker 提供实体影片列表命令。
package maker

import (
	"github.com/spf13/cobra"

	"github.com/FlanChanXwO/javdb-cli/internal/command"
	"github.com/FlanChanXwO/javdb-cli/internal/environment"
	"github.com/FlanChanXwO/javdb-cli/internal/i18n"
	"github.com/FlanChanXwO/javdb-cli/internal/session"
	sdkentity "github.com/FlanChanXwO/javdb-cli/sdk/entity"
)

// New builds the maker filmography command.
func New(options *session.Options, streams *environment.Streams) *cobra.Command {
	return command.New(sdkentity.KindMaker, "maker REF", i18n.T("command.maker"), options, streams)
}
