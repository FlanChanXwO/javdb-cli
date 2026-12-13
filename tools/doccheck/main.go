// Command doccheck 离线核对手写使用指南与 CLI 的公开命令树。
// 在仓库根目录运行 go run ./tools/doccheck。
package main

import (
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/FlanChanXwO/javdb-cli/internal/cli"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

type entries map[string]bool

// collect 按声明位置记录公开参数，继承参数只在父命令下出现一次。
func collect(cmd *cobra.Command, want entries) {
	if cmd.Hidden {
		return
	}
	path := cmd.CommandPath()
	if cmd.HasParent() {
		want["command: "+path] = true
		want["index: "+path] = true
	}
	for _, alias := range cmd.Aliases {
		want[path+" alias: "+alias] = true
	}
	cmd.LocalFlags().VisitAll(func(f *pflag.Flag) {
		if f.Hidden || (cmd.HasParent() && f.Name == "help") {
			return
		}
		want[path+" --"+f.Name] = true
		if f.Shorthand != "" {
			want[path+" -"+f.Shorthand] = true
		}
	})
	for _, child := range cmd.Commands() {
		collect(child, want)
	}
}

var (
	link    = regexp.MustCompile("\\]\\(([^)]+)\\)")
	flag    = regexp.MustCompile("`(-{1,2}[a-zA-Z0-9-]+)`")
	heading = regexp.MustCompile("^(#+) (.+)$")
)

type page struct {
	anchors  entries
	links    []string
	sections []string
}

var failed bool

// problem 保留所有差异，让维护者一次修正两种语言。
func problem(file, reason, detail string) {
	fmt.Fprintf(os.Stderr, "%s: %s: %s\n", file, reason, detail)
	failed = true
}

// slug 将指南使用的纯文本标题转成 GitHub 片段标识。
func slug(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == ' ':
			return '-'
		case unicode.IsLetter(r) || unicode.IsNumber(r) || r == '-' || r == '_':
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

// readPage 仅解析约定的标题、索引、参数首列及行内链接，跳过代码块。
func readPage(file string, want entries) page {
	p := page{anchors: entries{}}
	data, err := os.ReadFile(file)
	if err != nil {
		problem(file, "read", err.Error())
		return p
	}
	got := entries{}
	add := func(key string) {
		if got[key] {
			problem(file, "duplicate", key)
		}
		got[key] = true
	}
	path := ""
	fenced := false
	for line := range strings.Lines(string(data)) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "```") {
			fenced = !fenced
			continue
		}
		if fenced {
			continue
		}
		for _, m := range link.FindAllStringSubmatch(line, -1) {
			if !strings.Contains(m[1], ":") {
				p.links = append(p.links, m[1])
			}
		}
		if m := heading.FindStringSubmatch(line); m != nil {
			title := m[2]
			p.anchors[slug(title)] = true
			p.sections = append(p.sections, m[1])
			path = ""
			switch {
			case title == "Global options" || title == "全局参数":
				path = "javdb"
			case strings.HasPrefix(title, "javdb "):
				path = title
				add("command: " + path)
			}
		}
		if strings.HasPrefix(line, "| [`") {
			name, _, _ := strings.Cut(strings.TrimPrefix(line, "| [`"), "`]")
			add("index: javdb " + name)
			if !strings.Contains(line, "](#"+slug("javdb "+name)+")") {
				problem(file, "index target", name)
			}
		}
		if strings.HasPrefix(line, "| `-") {
			cell, _, _ := strings.Cut(line[2:], "|")
			for _, m := range flag.FindAllStringSubmatch(cell, -1) {
				add(path + " " + m[1])
			}
		}
		if strings.HasPrefix(line, "Aliases: ") || strings.HasPrefix(line, "别名：") {
			for i, v := range strings.Split(line, "`") {
				if i%2 == 1 {
					add(path + " alias: " + v)
				}
			}
		}
	}
	if fenced {
		problem(file, "unclosed code block", "```")
	}
	if filepath.Base(file) == "command.md" {
		for _, key := range slices.Sorted(maps.Keys(want)) {
			if !got[key] {
				problem(file, "missing", key)
			}
		}
		for _, key := range slices.Sorted(maps.Keys(got)) {
			if !want[key] {
				problem(file, "unexpected or misplaced", key)
			}
		}
	}
	return p
}

// checkLinks 按来源页面解析相对路径和标题锚点。
func checkLinks(file string, p page, pages map[string]page) {
	for _, ref := range p.links {
		name, anchor, _ := strings.Cut(ref, "#")
		target := file
		if name != "" {
			target = filepath.Join(filepath.Dir(file), name)
		}
		if _, err := os.Stat(target); err != nil {
			problem(file, "broken link", ref)
			continue
		}
		if anchor != "" && !pages[target].anchors[anchor] {
			problem(file, "broken anchor", ref)
		}
	}
}

// main 检查双语入口、专题页及命令树；任一差异使 CI 失败。
func main() {
	want := entries{}
	collect(cli.New(strings.NewReader(""), io.Discard, io.Discard), want)
	pages := map[string]page{}
	for _, file := range []string{"README.md", "README.zh-CN.md", "docs/usage/README.md"} {
		pages[file] = readPage(file, want)
	}
	for _, name := range []string{"README", "install", "command", "config", "script"} {
		en := "docs/usage/en/" + name + ".md"
		zh := "docs/usage/zh-CN/" + name + ".md"
		pages[en] = readPage(en, want)
		pages[zh] = readPage(zh, want)
		if !slices.Equal(pages[en].sections, pages[zh].sections) {
			problem(zh, "section structure differs from", en)
		}
	}
	for _, file := range slices.Sorted(maps.Keys(pages)) {
		checkLinks(file, pages[file], pages)
	}
	if failed {
		os.Exit(1)
	}
	fmt.Printf("Checked %d pages and %d CLI entries per language\n", len(pages), len(want))
}
