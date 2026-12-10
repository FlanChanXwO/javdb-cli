// prmeta 命令按受信仓库规则校验 PR 标题、模板与按需验证声明。
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/FlanChanXwO/javdb-cli/tools/internal/verificationpolicy"
)

var (
	headingChanges      = regexp.MustCompile(`(?m)^##[\t ]+(?:变更点[\t ]*/[\t ]*Changes|变更与原因(?:[\t ]*/[\t ]*Changes)?|Changes)[\t ]*$`)
	headingVerification = regexp.MustCompile(`(?m)^##[\t ]+(?:验证步骤[\t ]*/[\t ]*Verification|验证(?:[\t ]*/[\t ]*Verification)?|Verification)[\t ]*$`)
	headingChecklist    = regexp.MustCompile(`(?m)^##[\t ]+(?:检查清单(?:[\t ]*/[\t ]*Checklist)?|Checklist)[\t ]*$`)
	uncheckedChecklist  = regexp.MustCompile("(?m)^\\s*-\\s*\\[\\s\\]\\s+")
	htmlComment         = regexp.MustCompile("(?s)<!--.*?-->")
)

type result struct {
	TemplateOK   bool
	TemplateDesc string
	CommandsOK   bool
	CommandsDesc string
	Commands     verificationpolicy.Commands
	Hash         string
}

// commandFence is the only fenced block prmeta recognises. Every other fence
// language (including the retired `test` fence) is ordinary Markdown.
const commandFence = "commands"

// htmlEscapedFence is the entity-encoded form of ```; only the commands
// language is rejected so callers cannot smuggle a declaration past detection.
const htmlEscapedFence = "&#96;&#96;&#96;"

// main 选择模板校验或既有 /test 触发与命令解析入口。
func main() {
	titlePath := flag.String("title-file", "", "optional PR title file; required by metadata CI")
	bodyPath := flag.String("body-file", "", "pull request body file")
	commentPath := flag.String("comment-file", "", "trigger comment body file")
	checkTrigger := flag.Bool("check-trigger", false, "report whether the comment is a /test trigger")
	resolve := flag.Bool("resolve", false, "resolve the effective verification commands")
	whitelistPath := flag.String("whitelist", "tools/verification/command-whitelist.txt", "trusted command whitelist")
	cliName := flag.String("cli", "javdb", "repository CLI command name")
	workspace := flag.String("workspace", ".", "workspace used to validate declared file operands")
	githubOutput := flag.String("github-output", "", "GitHub Actions output file")
	commandsOutput := flag.String("commands-output", "", "optional commands JSON file")
	flag.Parse()

	// `--check-trigger` deliberately runs before any whitelist load: deciding
	// whether a comment is a trigger must not depend on policy configuration.
	if *checkTrigger {
		if *commentPath == "" {
			fatal(errors.New("comment-file is required with check-trigger"))
		}
		body, err := os.ReadFile(*commentPath)
		if err != nil {
			fatal(err)
		}
		trigger := testTrigger(string(body))
		if err := writeTriggerOutput(*githubOutput, trigger); err != nil {
			fatal(err)
		}
		fmt.Printf("trigger=%t\n", trigger)
		return
	}

	if *bodyPath == "" {
		fatal(errors.New("body-file is required"))
	}
	body, err := os.ReadFile(*bodyPath)
	if err != nil {
		fatal(err)
	}
	w, err := verificationpolicy.LoadWhitelist(*whitelistPath)
	if err != nil {
		fatal(fmt.Errorf("load whitelist: %w", err))
	}

	if *resolve {
		if *commentPath == "" {
			fatal(errors.New("comment-file is required with resolve"))
		}
		comment, err := os.ReadFile(*commentPath)
		if err != nil {
			fatal(err)
		}
		resolveEffective(os.Stdout, *githubOutput, string(body), string(comment), w, *cliName, *commandsOutput)
		return
	}

	validation := validate(string(body), w, *cliName, *workspace)
	if *titlePath != "" {
		title, err := os.ReadFile(*titlePath)
		if err != nil {
			fatal(err)
		}
		if err := validatePRTitle(string(title), string(body)); err != nil {
			validation.TemplateOK = false
			validation.TemplateDesc = err.Error()
		}
	}
	if *commandsOutput != "" {
		encoded, err := json.Marshal(validation.Commands)
		if err != nil {
			fatal(err)
		}
		if err := os.WriteFile(*commandsOutput, append(encoded, '\n'), 0o600); err != nil {
			fatal(err)
		}
	}
	if err := writeGitHubOutput(*githubOutput, validation); err != nil {
		fatal(err)
	}
	fmt.Printf("template_ok=%t\ncommands_ok=%t\nverification_hash=%s\n",
		validation.TemplateOK, validation.CommandsOK, validation.Hash)
	if !validation.TemplateOK || !validation.CommandsOK {
		os.Exit(1)
	}
}

// resolveEffective emits the effective verification commands for a /test run.
// An invalid override reports resolve_ok=false rather than exiting, so the
// trusted aggregator can post the failure result and reactions; it must never
// quietly fall back to the PR body (§5.4).
func resolveEffective(stdout *os.File, githubOutput, prBody, commentBody string, whitelist *verificationpolicy.Whitelist, cliName, commandsOutput string) {
	effective, err := resolveEffectiveCommands(prBody, commentBody, whitelist, cliName)
	overrideDeclared := commentDeclaresCommands(commentBody)
	if err != nil {
		if writeErr := writeResolveOutput(githubOutput, effective, overrideDeclared, false, err.Error()); writeErr != nil {
			fatal(writeErr)
		}
		fmt.Fprintf(stdout, "resolve_ok=false\nresolve_desc=%s\n", oneLine(err.Error()))
		return
	}
	if effective.Source != commandSourceNone && commandsOutput != "" {
		encoded, err := json.Marshal(effective.Commands)
		if err != nil {
			fatal(err)
		}
		if err := os.WriteFile(commandsOutput, append(encoded, '\n'), 0o600); err != nil {
			fatal(err)
		}
	}
	if err := writeResolveOutput(githubOutput, effective, overrideDeclared, true, ""); err != nil {
		fatal(err)
	}
	fmt.Fprintf(stdout, "effective_source=%s\neffective_hash=%s\neffective_count=%d\n",
		effective.Source, effective.Hash, len(effective.Commands.Commands))
}

// commentDeclaresCommands reports whether the comment carries a commands fence.
// It is used only for reporting; validation always goes through the single
// trusted parser.
func commentDeclaresCommands(commentBody string) bool {
	clean := htmlComment.ReplaceAllString(commentBody, "")
	blocks, err := commandBlocks(clean)
	if err != nil {
		return true
	}
	return len(blocks) > 0
}

// validate 独立报告模板与按需验证声明的检查结果。
func validate(body string, whitelist *verificationpolicy.Whitelist, cliName, workspace string) result {
	clean := htmlComment.ReplaceAllString(body, "")
	templateOK, description := validateTemplate(clean)
	answer := result{TemplateOK: templateOK, TemplateDesc: description, CommandsOK: true}

	// A single trusted parser serves both the PR-body gate and comment overrides;
	// §7 forbids a second parser or policy for override handling.
	declared, commands, err := parseDeclaration(clean, whitelist, cliName)
	if err != nil {
		answer.CommandsOK = false
		answer.CommandsDesc = err.Error()
		return answer
	}
	if !declared {
		// Zero declared blocks is valid: consumers treat it as no default commands.
		answer.CommandsDesc = "No default verification commands declared."
		return answer
	}
	answer.Commands = commands
	answer.Hash = hashCommands(commands)
	answer.CommandsDesc = commandCountDescription(len(commands.Commands))
	return answer
}

// commandCountDescription renders the §8.2 stable gate wording. Exactly one
// declared command reads in the singular; every other count is plural.
func commandCountDescription(count int) string {
	if count == 1 {
		return "1 default verification command accepted."
	}
	return fmt.Sprintf("%d default verification commands accepted.", count)
}

func commandBlocks(body string) ([]string, error) {
	lines := strings.Split(body, "\n")
	var blocks []string
	var current []string
	inTest := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !inTest {
			if strings.HasPrefix(trimmed, htmlEscapedFence) &&
				strings.TrimSpace(strings.TrimPrefix(trimmed, htmlEscapedFence)) == commandFence {
				return nil, errors.New("HTML-escaped commands fences are not supported")
			}
			if len(trimmed) >= 7 && trimmed[:3] == string([]byte{96, 96, 96}) && strings.TrimSpace(trimmed[3:]) == commandFence {
				inTest = true
				current = nil
			}
			continue
		}
		if trimmed == string([]byte{96, 96, 96}) {
			blocks = append(blocks, strings.Join(current, "\n"))
			inTest = false
			continue
		}
		current = append(current, line)
	}
	if inTest {
		return nil, errors.New("The commands block is not closed.")
	}
	return blocks, nil
}

func writeGitHubOutput(path string, validation result) error {
	if path == "" {
		return nil
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o600)
	if err != nil {
		return err
	}
	defer file.Close()
	commands, err := json.Marshal(validation.Commands)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(file,
		"template_ok=%t\ntemplate_desc=%s\ncommands_ok=%t\ncommands_desc=%s\nverification_hash=%s\ncommands=%s\ncommand_count=%d\n",
		validation.TemplateOK,
		oneLine(validation.TemplateDesc),
		validation.CommandsOK,
		oneLine(validation.CommandsDesc),
		validation.Hash,
		commands,
		len(validation.Commands.Commands),
	)
	return err
}

func oneLine(value string) string {
	return strings.NewReplacer("\r", " ", "\n", " ").Replace(value)
}

func writeTriggerOutput(path string, trigger bool) error {
	if path == "" {
		return nil
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o600)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = fmt.Fprintf(file, "trigger=%t\n", trigger)
	return err
}

// writeResolveOutput publishes the effective-command outcome. override_declared
// distinguishes "no comment declaration" from "declaration rejected", which the
// workflow needs in order to fail closed only when the user actually asked for
// an override (§8.3 keeps this separate from the PR commands gate).
func writeResolveOutput(path string, effective effectiveCommands, overrideDeclared, ok bool, description string) error {
	if path == "" {
		return nil
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o600)
	if err != nil {
		return err
	}
	defer file.Close()
	commands, err := json.Marshal(effective.Commands)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(file,
		"resolve_ok=%t\nresolve_desc=%s\neffective_source=%s\neffective_hash=%s\neffective_count=%d\noverride_declared=%t\neffective_commands=%s\n",
		ok,
		oneLine(description),
		effective.Source,
		effective.Hash,
		len(effective.Commands.Commands),
		overrideDeclared,
		commands,
	)
	return err
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(2)
}
