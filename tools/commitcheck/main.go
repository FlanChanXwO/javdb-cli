/*
MIT License

Copyright (c) 2026 AlonaBot contributors

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
*/

// commitcheck 命令校验消息文件、Git 编辑稿及相对基线新增的提交。
package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/FlanChanXwO/javdb-cli/tools/internal/commitpolicy"
)

const (
	scissorsLine     = "------------------------ >8 ------------------------\n"
	defaultComment   = "#"
	autoCommentChars = "#;@!$%^&|:"
)

// main 根据输入方式校验单条消息或 Git 提交范围，失败时退出。
func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run 根据参数选择标准输入、消息文件、钩子编辑稿或提交范围。
func run(args []string) error {
	switch {
	case len(args) == 0:
		message, err := io.ReadAll(os.Stdin)
		if err != nil {
			return fmt.Errorf("read message: %w", err)
		}

		return commitpolicy.Validate(string(message))
	case len(args) == 1:
		message, err := os.ReadFile(args[0])
		if err != nil {
			return fmt.Errorf("read commit message: %w", err)
		}

		return commitpolicy.Validate(string(message))
	case len(args) == 2 && args[0] == "--commit-msg":
		return validateCommitMessage(args[1])
	case len(args) == 3 && args[0] == "--range":
		return validateRange(args[1], args[2])
	default:
		return fmt.Errorf("usage: commitcheck [message-file | --commit-msg message-file | --range base head]")
	}
}

// validateCommitMessage 校验钩子收到的编辑稿，按 Git 的默认行为和仓库配置清理输入，不改写文件。
func validateCommitMessage(path string) error {
	// 1. 读取编辑稿和清理模式，区分 Git 是否调用编辑器。
	message, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read commit message: %w", err)
	}

	config := exec.Command("git", "config", "--default", "default", "--get", "commit.cleanup")
	config.Stderr = os.Stderr
	output, err := config.Output()
	if err != nil {
		return fmt.Errorf("read commit cleanup mode: %w", err)
	}

	// shortcut: 清理模式来自仓库配置，待 Git 向钩子提供本次 --cleanup 时采用传入值。
	mode := strings.TrimSpace(string(output))
	edited := os.Getenv("GIT_EDITOR") != ":"
	stripComments := mode == "strip" || mode == "default" && edited

	// 2. 先剪掉 Git 附加的差异区，再清除注释和空白。
	var autoPrefix string
	if edited || stripComments {
		prefix, err := configuredCommentPrefix()
		if err != nil {
			return err
		}
		if strings.EqualFold(prefix, "auto") {
			prefix = ""
			if edited {
				prefix = findAutoCommentPrefix(message)
			}

			// shortcut: 编辑提示被删除后只能按当前稿件推算，待 Git 传入实际前缀时采用传入值。
			if prefix == "" && stripComments {
				prefix, err = selectAutoCommentPrefix(message)
				if err != nil {
					return err
				}
			}

			autoPrefix = prefix
		}

		if edited && prefix != "" {
			message = message[:scissorsOffset(message, prefix)]
		}
	}

	if mode != "verbatim" {
		var args []string
		if autoPrefix != "" {
			args = append(args, "-c", "core.commentChar="+autoPrefix)
		}

		args = append(args, "stripspace")
		if stripComments {
			args = append(args, "--strip-comments")
		}
		cleanup := exec.Command("git", args...)

		cleanup.Stdin = bytes.NewReader(message)
		cleanup.Stderr = os.Stderr
		message, err = cleanup.Output()
		if err != nil {
			return fmt.Errorf("clean commit message: %w", err)
		}
	}

	// 3. 使用与 CI 范围校验相同的标题和正文规则。
	return commitpolicy.Validate(string(message))
}

// configuredCommentPrefix 读取 Git 配置中最后生效的注释前缀，缺省时返回 #。
func configuredCommentPrefix() (string, error) {
	command := exec.Command("git", "config", "--null", "--get-regexp", `^core\.comment(char|string)$`)
	command.Stderr = os.Stderr
	output, err := command.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok && exit.ExitCode() == 1 {
			return defaultComment, nil
		}

		return "", fmt.Errorf("read commit comment prefix: %w", err)
	}

	entries := strings.TrimSuffix(string(output), "\x00")
	_, prefix, _ := strings.Cut(entries[strings.LastIndexByte(entries, 0)+1:], "\n")
	return prefix, nil
}

// scissorsOffset 返回剪切线的起始偏移，找不到时返回消息长度。
func scissorsOffset(message []byte, prefix string) int {
	scissors := []byte(prefix + " " + scissorsLine)
	if bytes.HasPrefix(message, scissors) {
		return 0
	}
	if offset := bytes.Index(message, append([]byte{'\n'}, scissors...)); offset >= 0 {
		return offset + 1
	}

	return len(message)
}

// findAutoCommentPrefix 从剪切线或 Git 编辑提示还原注释前缀，缺少线索时返回空串。
func findAutoCommentPrefix(message []byte) string {
	// 1. 优先使用剪切线，正文里可能先出现其他前缀的示例。
	var prefix string
	var previous, confirmed string
	for line := range bytes.Lines(message) {
		if previous != "" && bytes.HasPrefix(line, []byte(previous+" ")) {
			confirmed = previous
		}

		previous = ""
		if len(line) == len(scissorsLine)+2 && line[1] == ' ' &&
			strings.ContainsRune(autoCommentChars, rune(line[0])) && string(line[2:]) == scissorsLine {
			previous = string(line[:1])
			prefix = previous
		}
	}

	if confirmed != "" {
		return confirmed
	}
	if prefix != "" {
		return prefix
	}

	// 2. Git 的编辑提示会引用自己的注释字符，并用一行空注释分隔状态区。
	var hint byte
	for line := range bytes.Lines(message) {
		line = bytes.TrimRight(line, " \t\r\n")
		if len(line) == 0 || line[0] != hint {
			hint = 0
		}
		if hint != 0 && len(line) == 1 {
			prefix = string(hint)
		}
		if len(line) > 2 && line[1] == ' ' && strings.IndexByte(autoCommentChars, line[0]) >= 0 &&
			bytes.Contains(line[2:], []byte{'\'', line[0], '\''}) {
			hint = line[0]
		}
	}

	return prefix
}

// selectAutoCommentPrefix 按 Git 的候选顺序从未编辑的提交说明选择行首未占用的字符。
func selectAutoCommentPrefix(message []byte) (string, error) {
	// 1. 定位 Git 选前缀时忽略的末尾注释、冲突文件列表和剪切区。
	end := scissorsOffset(message, defaultComment)
	var offset, trailing int
	inConflicts := false
	for line := range bytes.Lines(message[:end]) {
		switch {
		case line[0] == defaultComment[0] || line[0] == '\n':
			if trailing == 0 {
				trailing = offset
			}
		case string(line) == "Conflicts:\n":
			inConflicts = true
			if trailing == 0 {
				trailing = offset
			}
		case inConflicts && line[0] == '\t':
		case trailing != 0:
			trailing = 0
			inConflicts = false
		}

		offset += len(line)
	}
	if trailing != 0 {
		end = trailing
	}

	// 2. Git 在 LF 或 CR 后都按行首排除候选字符。
	var used [256]bool
	if len(message) > 0 {
		used[message[0]] = true
	}
	for i := 1; i < end; i++ {
		if message[i-1] == '\n' || message[i-1] == '\r' {
			used[message[i]] = true
		}
	}
	for i := range len(autoCommentChars) {
		if !used[autoCommentChars[i]] {
			return autoCommentChars[i : i+1], nil
		}
	}

	return "", fmt.Errorf("unable to select an unused git comment character")
}

// validateRange 校验 head 中相对于 base 新增的每条提交，并在失败时报告提交 ID。
func validateRange(base, head string) error {
	// 1. 按 NUL 分隔读取提交 ID 与完整消息，保留多行正文。
	command := exec.Command("git", "log", "-z", "--format=%H%x00%B", base+".."+head, "--")
	command.Stderr = os.Stderr
	output, err := command.Output()
	if err != nil {
		return fmt.Errorf("read commit range: %w", err)
	}
	if len(output) == 0 {
		return nil
	}

	records := bytes.Split(bytes.TrimSuffix(output, []byte{0}), []byte{0})

	// 2. 逐条使用相同规则校验提交正文和摘要。
	if len(records)%2 != 0 {
		return fmt.Errorf("invalid commit records")
	}

	var failures []string
	for i := 0; i < len(records); i += 2 {
		if err := commitpolicy.Validate(string(records[i+1])); err != nil {
			failures = append(failures, fmt.Sprintf("%s: %v", records[i], err))
		}
	}

	if len(failures) > 0 {
		return fmt.Errorf("invalid commit messages:\n%s", strings.Join(failures, "\n"))
	}
	return nil
}
