// Package captcha 定义验证码识别契约并按已安装模型选择具体实现。
package captcha

import (
	"context"
	"fmt"

	"github.com/FlanChanXwO/javdb-cli/internal/models"
)

// Recognizer 识别验证码；调用方在本次使用结束后调用 Close 释放模型资源。
type Recognizer interface {
	Recognize(context.Context, []byte) (string, error)
	Close()
}

// Loader 将模型加载函数适配为可注入的加载器，资源安装由 models 管理。
type Loader func(context.Context, models.State) (Recognizer, error)

// Open 使用注入的加载函数创建识别器。
func (load Loader) Open(ctx context.Context, state models.State) (Recognizer, error) {
	return load(ctx, state)
}

// Open 加载已安装的模型，返回统一识别接口或完整的加载错误。
func Open(ctx context.Context, state models.State) (Recognizer, error) {
	switch state.Model.Adapter {
	case "ddddocr-ctc-v1":
		return openDDDDOCR(ctx, state)
	default:
		return nil, fmt.Errorf("unsupported captcha adapter %q", state.Model.Adapter)
	}
}
