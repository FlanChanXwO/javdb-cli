//go:build !((darwin || linux || windows) && (amd64 || arm64))

package captcha

import (
	"context"
	"fmt"
	"runtime"

	"github.com/FlanChanXwO/javdb-cli/internal/models"
)

// openDDDDOCR 在缺少原生运行支持的平台报告明确错误，保留其他 CLI 功能的构建。
func openDDDDOCR(context.Context, models.State) (Recognizer, error) {
	return nil, fmt.Errorf("ddddocr ONNX inference is unavailable for %s/%s", runtime.GOOS, runtime.GOARCH)
}
