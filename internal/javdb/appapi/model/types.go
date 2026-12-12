// Package model 定义 JavDB App API 的稳定配置、响应和领域类型。
package model

import (
	"encoding/json"
	"time"

	sdkentity "github.com/FlanChanXwO/javdb-cli/sdk/entity"
	javdbapi "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
)

const (
	// StartupPath 是认证资料回退与线路探测共享的启动端点。
	StartupPath = "/api/v1/startup"
	// AppVersion 是请求使用的 App 版本字符串。
	AppVersion = "1.9.28"
	// AppVersionNumber 是请求使用的数值版 App 版本。
	AppVersionNumber = "10928"
	// UserAgent 是 App API 使用的 User-Agent。
	UserAgent = "Dart/3.4 (dart:io)"

	// HostMirror 是默认的 JavDB API 镜像地址。
	HostMirror = "https://jdforrepam.com"
	// HostMain 是 JavDB 主站地址。
	HostMain = "https://javdb.com"
)

// Zones 是电影类型到 App API 数字掩码的映射。
var Zones = map[string]int{
	javdbapi.ZoneCensored:   0,
	javdbapi.ZoneUncensored: 1,
	javdbapi.ZoneWestern:    2,
	javdbapi.ZoneFC2:        3,
}

// MainFlags 是 filter_by 支持的 main 属性字母。
var MainFlags = map[string]bool{
	"p": true, "m": true, "c": true, "s": true, "i": true, "v": true,
}

// EntityLetters 将实体类型映射为 filter_by 字母。
var EntityLetters = map[string]string{
	sdkentity.KindActor:    "a",
	sdkentity.KindSeries:   "s",
	sdkentity.KindMaker:    "m",
	sdkentity.KindDirector: "d",
	sdkentity.KindCode:     "c",
	sdkentity.KindList:     "l",
}

// Options 配置一个签名的 App API client。
type Options struct {
	Host       string
	Token      string
	DeviceUUID string
	Proxy      string
	Timeout    time.Duration
	Language   string
	// Retries 覆盖普通请求的默认重试次数。nil 表示使用默认（2 次）；显式 0 用于测速等
	// 需要单次真实请求的探测场景。该内部设置不进入公开 SDK 的自动选线接口。
	Retries *int
	// Device profile（可选覆盖项）。
	AppChannel    string
	SystemVersion string
	DeviceModel   string
	DeviceName    string
}

// LoginResponse 是 POST /api/v1/sessions 的 data payload。
type LoginResponse struct {
	Token       string                     `json:"token"`
	AccessToken string                     `json:"access_token"`
	User        json.RawMessage            `json:"user"`
	Raw         map[string]json.RawMessage `json:"-"`
}
