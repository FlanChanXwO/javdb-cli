package auth

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/FlanChanXwO/javdb-cli/internal/common/jsonx"
	"github.com/FlanChanXwO/javdb-cli/internal/environment"
	"github.com/FlanChanXwO/javdb-cli/internal/i18n"
	"github.com/FlanChanXwO/javdb-cli/internal/session"
	"github.com/FlanChanXwO/javdb-cli/internal/session/authstore"
)

const signedInStatus = "signed_in"

// NewLogin 构造交互及 AI 两阶段登录命令，成功后保存账号，JSON 输出只含公开身份。
func NewLogin(options *session.Options, streams *environment.Streams) *cobra.Command {
	var username, password, challengeID, captcha, credentialsFile string
	var asJSON bool
	use := true
	command := &cobra.Command{
		Use:   "login",
		Short: i18n.T("command.auth_login"),
		Long:  i18n.T("auth.login_description"),
		RunE: func(command *cobra.Command, args []string) error {
			// 1. 校验两阶段参数组合，再决定本次调用的登录阶段。
			captcha = strings.TrimSpace(captcha)
			if (challengeID == "") != (captcha == "") {
				return errors.New(i18n.T("auth.challenge_pair"))
			}
			if credentialsFile != "" && (username != "" || password != "") {
				return errors.New(i18n.T("auth.credentials_file_conflict"))
			}
			ctx := command.Context()

			// 2. 准备阶段只获取验证码并结束，账号凭据留到完成阶段读取。
			if asJSON && challengeID == "" {
				if username != "" || password != "" || credentialsFile != "" {
					return errors.New(i18n.T("auth.prepare_credentials"))
				}
				prepared, err := session.PrepareLogin(ctx, options)
				if err != nil {
					return err
				}
				data, err := jsonx.MarshalLine(prepared)
				if err != nil {
					return err
				}
				_, err = streams.Out.Write(data)
				return err
			}

			// 3. 按指定来源读取凭据；提供挑战 ID 时恢复登录并返回公开身份。
			if credentialsFile != "" || challengeID != "" {
				var err error
				username, password, err = loginCredentials(username, password, credentialsFile)
				if err != nil {
					return err
				}
			}
			var identity session.LoginIdentity
			if challengeID != "" {
				var err error
				identity, err = session.CompleteLogin(ctx, challengeID, captcha, username, password, use)
				if err != nil {
					return err
				}
				if asJSON {
					data, err := jsonx.MarshalLine(struct {
						Status string `json:"status"`
						session.LoginIdentity
					}{Status: signedInStatus, LoginIdentity: identity})
					if err != nil {
						return err
					}
					_, err = streams.Out.Write(data)
					return err
				}
				_, err = fmt.Fprintf(streams.Out, i18n.T("auth.signed_in"), identity.Username, identity.UserID)
				return err
			}

			// 4. 前台登录复用同一 reader，保留用户名、密码和验证码的预读输入。
			input := bufio.NewReader(streams.In)
			c, err := session.New(options, "")
			if err != nil {
				return err
			}
			if username == "" {
				username, err = PromptUsername(input, streams.Err)
				if err != nil {
					return err
				}
			}
			if password == "" {
				terminal, _ := streams.In.(*os.File)
				password, err = promptPassword(input, streams.Err, terminal)
				if err != nil {
					return err
				}
			}
			challenge, err := c.FetchLoginCaptcha(ctx)
			if err != nil {
				return &session.LoginError{Key: "auth.login_failed", Cause: err}
			}
			answer, err := PromptLoginCaptcha(ctx, challenge, input, streams.Err)
			if err != nil {
				return err
			}
			_, err = c.LoginWithCaptcha(ctx, username, password, challenge.Key, answer)
			if err != nil {
				return &session.LoginError{Key: "auth.login_failed", Cause: err}
			}
			identity, err = session.PersistLogin(ctx, c, username, password, use)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(streams.Out, i18n.T("auth.signed_in"), identity.Username, identity.UserID)
			return err
		},
	}
	command.Flags().StringVarP(&username, "username", "u", "", i18n.T("flag.username"))
	command.Flags().StringVarP(&password, "password", "p", "", i18n.T("flag.password"))
	command.Flags().BoolVar(&use, "use", true, i18n.T("flag.default_account"))
	command.Flags().BoolVar(&asJSON, "json", false, i18n.T("flag.json"))
	command.Flags().StringVar(&challengeID, "challenge", "", i18n.T("flag.login_challenge"))
	command.Flags().StringVar(&captcha, "captcha", "", i18n.T("flag.login_captcha"))
	command.Flags().StringVar(&credentialsFile, "credentials-file", "", i18n.T("flag.credentials_file"))
	return command
}

// loginCredentials 在进程内读取已授权文件或默认账号凭据，返回读取与缺失错误。
func loginCredentials(username, password, path string) (string, string, error) {
	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return "", "", err
		}
		var credentials struct {
			Username string `json:"username"`
			Account  string `json:"account"`
			Password string `json:"password"`
		}
		if err := json.Unmarshal(data, &credentials); err != nil {
			return "", "", fmt.Errorf("decode credentials file: %w", err)
		}
		username, password = credentials.Username, credentials.Password
		// account 兼容用户已有凭据文件，username 对应上游字段。
		if username == "" {
			username = credentials.Account
		}
	} else if username == "" && password == "" {
		_, store, err := authstore.Open()
		if err != nil {
			return "", "", err
		}
		account, err := store.Default()
		if err != nil {
			return "", "", &session.LoginError{Key: "auth.credentials_required", Cause: err}
		}
		username, password = account.Username, account.Password
	}
	if username == "" || password == "" {
		return "", "", errors.New(i18n.T("auth.credentials_required"))
	}
	return username, password, nil
}
