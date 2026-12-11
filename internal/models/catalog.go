// Package models 管理随 CLI 发布的受信模型清单与本机资源。
package models

import (
	"embed"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
)

//go:embed catalog.json resources/*
var bundled embed.FS

// CaptchaPurpose 是登录验证码识别用途。
const CaptchaPurpose = "captcha"

// DefaultCaptcha 是首次使用时的验证码模型修订。
const DefaultCaptcha = "ddddocr/common-old@r1"

// Resource 描述固定来源的资源；Archive 为空时直接保存为 Name。
type Resource struct {
	Name    string            `json:"name"`
	URL     string            `json:"url"`
	SHA256  string            `json:"sha256"`
	Archive string            `json:"archive,omitempty"`
	Size    int64             `json:"size"`
	Files   map[string]string `json:"files,omitempty"`
}

// Spec 定义一个可安装的模型修订与识别适配器。
type Spec struct {
	ID        string     `json:"id"`
	Revision  string     `json:"revision"`
	Purposes  []string   `json:"purposes"`
	Adapter   string     `json:"adapter"`
	Runtime   string     `json:"runtime"`
	Resources []Resource `json:"resources"`
}

// Ref 返回包含资源修订的完整模型标识。
func (s Spec) Ref() string { return s.ID + "@" + s.Revision }

// RuntimeSpec 描述某平台运行库的归属、归档及实际库文件。
type RuntimeSpec struct {
	ID       string   `json:"id"`
	Version  string   `json:"version"`
	Platform string   `json:"platform"`
	Library  string   `json:"library"`
	Resource Resource `json:"resource"`
}

type catalog struct {
	Models   []Spec        `json:"models"`
	Runtimes []RuntimeSpec `json:"runtimes"`
}

// trustedCatalog 从嵌入文件读取清单，每次返回独立值，避免调用方修改受信定义。
func trustedCatalog() catalog {
	data, err := bundled.ReadFile("catalog.json")
	if err != nil {
		panic(err)
	}
	var c catalog
	if err := json.Unmarshal(data, &c); err != nil {
		panic(err)
	}
	return c
}

// List 返回当前 CLI 可安装的模型修订。
func List() []Spec { return trustedCatalog().Models }

// Lookup 精确匹配受信模型及其修订，拒绝未知标识与任意路径。
func Lookup(ref string) (Spec, error) {
	for _, s := range List() {
		if s.Ref() == ref {
			return s, nil
		}
	}
	return Spec{}, fmt.Errorf("unknown trusted model %q", ref)
}

// ForPurpose 检查模型是否支持指定用途。
func ForPurpose(purpose, ref string) (Spec, error) {
	s, err := Lookup(ref)
	if err != nil {
		return Spec{}, err
	}
	if !slices.Contains(s.Purposes, purpose) {
		return Spec{}, fmt.Errorf("model %q does not support purpose %q", ref, purpose)
	}
	return s, nil
}

// Selected 解析用途绑定；验证码用途缺省采用随 CLI 发布的默认模型。
func Selected(bindings map[string]string, purpose string) (Spec, error) {
	ref, exists := bindings[purpose]
	if !exists && purpose == CaptchaPurpose {
		ref = DefaultCaptcha
	}
	return ForPurpose(purpose, ref)
}

// runtimeFor 通过清单解析模型在当前平台所需的运行库。
func runtimeFor(s Spec, platform string) (RuntimeSpec, error) {
	for _, r := range trustedCatalog().Runtimes {
		if r.ID+"/"+r.Version == s.Runtime && r.Platform == platform {
			return r, nil
		}
	}
	return RuntimeSpec{}, fmt.Errorf("runtime %q is unavailable for %s", s.Runtime, platform)
}

// modelPath 返回固定清单身份对应的目录，调用方须先通过 Lookup 解析输入。
func (m *Manager) modelPath(s Spec) string {
	return filepath.Join(m.root, "models", filepath.FromSlash(s.ID), s.Revision)
}

// runtimePath 返回独立于模型的共享运行库目录。
func (m *Manager) runtimePath(r RuntimeSpec) string {
	return filepath.Join(m.root, "runtimes", r.ID, r.Version, r.Platform)
}
