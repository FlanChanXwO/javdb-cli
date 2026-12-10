package auth

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"

	"github.com/FlanChanXwO/javdb-cli/internal/i18n"
	javdb "github.com/FlanChanXwO/javdb-cli/sdk"
)

// PromptUsername 从指定输入读取非空用户名。
func PromptUsername(in io.Reader, out io.Writer) (string, error) {
	if _, err := fmt.Fprint(out, i18n.T("auth.username_prompt")); err != nil {
		return "", err
	}
	reader, ok := in.(*bufio.Reader)
	if !ok {
		reader = bufio.NewReader(in)
	}
	line, err := readPromptLine(reader)
	if err != nil {
		return "", err
	}
	u := strings.TrimSpace(line)
	if u == "" {
		return "", errors.New(i18n.T("auth.username_required"))
	}
	return u, nil
}

// PromptPassword 从标准输入读取密码，终端输入关闭回显。
func PromptPassword(out io.Writer) (string, error) {
	return promptPassword(bufio.NewReader(os.Stdin), out, os.Stdin)
}

// promptPassword 复用同一输入流，分别读取缓冲输入或终端隐藏密码。
func promptPassword(in *bufio.Reader, out io.Writer, terminal *os.File) (string, error) {
	if _, err := fmt.Fprint(out, i18n.T("auth.password_prompt")); err != nil {
		return "", err
	}
	if terminal == nil || !term.IsTerminal(int(terminal.Fd())) {
		// 管道和脚本输入沿用当前缓冲 reader，避免吞掉后续验证码。
		password, err := readPromptLine(in)
		if err != nil {
			return "", err
		}
		if password == "" {
			return "", errors.New(i18n.T("auth.password_required"))
		}
		return password, nil
	}
	b, err := term.ReadPassword(int(terminal.Fd()))
	if _, newlineErr := fmt.Fprintln(out); newlineErr != nil {
		return "", errors.Join(err, newlineErr)
	}
	if err != nil {
		return "", err
	}
	if len(b) == 0 {
		return "", errors.New(i18n.T("auth.password_required"))
	}
	return string(b), nil
}

// readPromptLine 读取一行并移除行尾，保留实际 I/O 错误。
func readPromptLine(in *bufio.Reader) (string, error) {
	line, err := in.ReadString('\n')
	if err != nil && (!errors.Is(err, io.EOF) || len(line) == 0) {
		return "", err
	}
	return strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r"), nil
}

// PromptLoginCaptcha 私有保存图片并读取用户答案；等待期间保留图片，返回时清理。
func PromptLoginCaptcha(ctx context.Context, challenge javdb.LoginCaptcha, in *bufio.Reader, out io.Writer) (answer string, err error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	file, err := os.CreateTemp("", "javdb-captcha-*.gif")
	if err != nil {
		return "", err
	}
	defer func() {
		if removeErr := os.Remove(file.Name()); removeErr != nil {
			err = errors.Join(err, removeErr)
		}
	}()
	if _, writeErr := file.Write(challenge.Image); writeErr != nil {
		return "", errors.Join(writeErr, file.Close())
	}
	if err := file.Close(); err != nil {
		return "", err
	}
	if _, err := fmt.Fprintf(out, i18n.T("auth.captcha_prompt"), file.Name(), int(challenge.ExpiresIn.Seconds())); err != nil {
		return "", err
	}
	line, err := readPromptLine(in)
	if err != nil {
		return "", err
	}
	answer = strings.TrimSpace(line)
	if answer == "" {
		return "", errors.New(i18n.T("auth.captcha_required"))
	}
	return answer, ctx.Err()
}
