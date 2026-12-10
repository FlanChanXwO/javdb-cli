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

// Package commitpolicy 定义提交消息、PR 标题和 squash 消息共用的格式规则。
package commitpolicy

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

const breakingPrefix = "BREAKING CHANGE:"

var subjectPattern = regexp.MustCompile(`^(feat|fix|docs|refactor|test|ci|build|chore|perf|revert|style)\([a-z0-9]+(-[a-z0-9]+)*\)(!)?: (.+)$`)

// Validate 校验标题中的类型、模块、中文摘要和正文中的破坏性变更说明。
func Validate(message string) error {
	// 1. 检查标题格式及中文摘要。
	subject, body, _ := strings.Cut(strings.ReplaceAll(message, "\r\n", "\n"), "\n")
	parts := subjectPattern.FindStringSubmatch(subject)
	if parts == nil || strings.TrimSpace(parts[4]) != parts[4] {
		return fmt.Errorf("title must use type(scope): Chinese summary or type(scope)!: Chinese summary")
	}

	if !strings.ContainsFunc(parts[4], func(r rune) bool { return unicode.Is(unicode.Han, r) }) {
		return fmt.Errorf("summary must contain Chinese characters")
	}

	// 2. 确认破坏性变更标记与实际正文说明一致。
	breaking := parts[3] == "!"
	for _, line := range strings.Split(body, "\n") {
		if explanation, found := strings.CutPrefix(line, breakingPrefix); found {
			if !breaking {
				return fmt.Errorf("breaking change footer requires ! in the title")
			}
			if strings.TrimSpace(explanation) != "" {
				return nil
			}
		}
	}

	if breaking {
		return fmt.Errorf("breaking title requires a nonempty BREAKING CHANGE: explanation")
	}
	return nil
}
