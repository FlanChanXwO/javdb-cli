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
	if in.Buffered() > 0 || terminal == nil || !term.IsTerminal(int(terminal.Fd())) {
		// 已预读的粘贴内容和管道输入沿用同一 reader，保留后续验证码。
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
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	return strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r"), nil
}

// readCaptchaLine 等待输入或取消；输入由调用方持有，读取协程在输入到达或关闭时退出。
func readCaptchaLine(ctx context.Context, in *bufio.Reader) (string, error) {
	type inputResult struct {
		line string
		err  error
	}
	result := make(chan inputResult, 1)
	go func() {
		line, readErr := readPromptLine(in)
		result <- inputResult{line: line, err: readErr}
	}()
	var input inputResult
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case input = <-result:
	}
	return input.line, input.err
}
