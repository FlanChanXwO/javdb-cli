package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/FlanChanXwO/javdb-cli/tools/internal/commitpolicy"
)

// requiredConfirmations 与当前模板的确认项保持一致，避免无关勾选通过新模板校验。
var requiredConfirmations = []string{
	"改动在已确认范围内，不含凭据、真实用户数据或本地临时测试",
	"没有新增依赖，或已取得维护者明确批准并说明用途",
	"已按编码规范检查包文档、命名、注释与测试提交范围，或本次不涉及代码",
	"相关契约、文档和生成源已同步，或本次不需要同步",
}

const markdownFenceMinimum = 3

var (
	currentChanges       = regexp.MustCompile(`(?m)^##[\t ]+(?:变更与原因(?:[\t ]*/[\t ]*Changes)?|Changes)[\t ]*$`)
	headingCompatibility = regexp.MustCompile(`(?m)^##[\t ]+(?:兼容性与风险(?:[\t ]*/[\t ]*Compatibility and risks)?|Compatibility and risks)[\t ]*$`)
	sectionBoundary      = regexp.MustCompile(`(?m)^##[\t ]+`)
)

// templateSection 绑定模板段落的标题形式与检查结果名称。
type templateSection struct {
	heading *regexp.Regexp
	name    string
}

// validateTemplate 校验新模板的实际内容，同时保留已打开 PR 使用的旧段落标题。
func validateTemplate(body string) (bool, string) {
	clean := templateText(body)
	current := currentChanges.MatchString(clean)
	sections := []templateSection{
		{headingChanges, "Changes"}, {headingVerification, "Verification"}, {headingChecklist, "Checklist"},
	}
	if current {
		sections = append(sections, templateSection{headingCompatibility, "Compatibility and risks"})
	}
	var missing []string
	for _, section := range sections {
		if !section.heading.MatchString(clean) {
			missing = append(missing, section.name)
		}
	}
	if len(missing) > 0 {
		return false, "Missing required PR section(s): " + strings.Join(missing, ", ") + "."
	}
	if uncheckedChecklist.MatchString(clean) {
		return false, "Complete all required checklist items."
	}
	if current {
		for _, section := range sections {
			location := section.heading.FindStringIndex(clean)
			content := clean[location[1]:]
			if next := sectionBoundary.FindStringIndex(content); next != nil {
				content = content[:next[0]]
			}
			if strings.TrimSpace(content) == "" {
				return false, "Missing section content: " + section.name + "."
			}
		}
		for _, required := range requiredConfirmations {
			found := false
			for _, line := range strings.Split(clean, "\n") {
				line = strings.TrimSpace(line)
				if (strings.HasPrefix(line, "- [x] ") || strings.HasPrefix(line, "- [X] ")) && strings.TrimSpace(line[6:]) == required {
					found = true
					break
				}
			}
			if !found {
				return false, "Missing checklist confirmation: " + required
			}
		}
	}
	return true, "Required PR sections and checklist are complete."
}

// validatePRTitle 与提交、squash 共用规则；围栏和模板提示中的示例不充当破坏性变更说明。
func validatePRTitle(title, body string) error {
	title = strings.TrimSuffix(strings.TrimSuffix(title, "\n"), "\r")
	if strings.ContainsAny(title, "\r\n") {
		return fmt.Errorf("PR title must be a single line")
	}
	return commitpolicy.Validate(title + "\n" + templateText(body))
}

// templateText 为模板校验保留正文，用占位符替换代码块，命令解析仍由原有 parseDeclaration 负责。
func templateText(body string) string {
	body = htmlComment.ReplaceAllString(strings.ReplaceAll(body, "\r\n", "\n"), "")
	var result strings.Builder
	var marker byte
	var width int
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		count := 0
		if trimmed != "" && (trimmed[0] == '`' || trimmed[0] == '~') {
			for count < len(trimmed) && trimmed[count] == trimmed[0] {
				count++
			}
		}
		if marker != 0 {
			if count >= width && trimmed[0] == marker && strings.TrimSpace(trimmed[count:]) == "" {
				marker = 0
			}
			continue
		}
		if count >= markdownFenceMinimum {
			marker, width = trimmed[0], count
			result.WriteString("[code block]\n")
			continue
		}
		result.WriteString(line)
		result.WriteByte('\n')
	}
	return result.String()
}
