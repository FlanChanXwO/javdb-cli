//go:build (darwin || linux || windows) && (amd64 || arm64)

package captcha

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image/gif"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/FlanChanXwO/javdb-cli/internal/models"
	"github.com/FlanChanXwO/javdb-cli/internal/models/onnx"
)

const alphabet = "abcdefghijklmnopqrstuvwxyz"
const answerLength = 5
const inputHeight = 64

// 验证码使用小图；分别约束源图与缩放像素，避免极端长宽比造成放大分配。
const maxCaptchaPixels = 1 << 20
const maxCaptchaBytes = 2 << 20

// ddddocrRecognizer 持有 ddddocr 适配器的字符映射和原生推理会话。
type ddddocrRecognizer struct {
	runner     *onnx.Runner
	indices    []int
	vocabulary int
}

var _ Recognizer = (*ddddocrRecognizer)(nil)

// openDDDDOCR 从已安装资源创建 ddddocr 识别器，加载失败时返回原始原因。
func openDDDDOCR(ctx context.Context, state models.State) (Recognizer, error) {
	data, err := os.ReadFile(filepath.Join(state.Path, "charset.json"))
	if err != nil {
		return nil, err
	}
	var charset []string
	if err := json.Unmarshal(data, &charset); err != nil {
		return nil, fmt.Errorf("decode captcha charset: %w", err)
	}
	indices := make([]int, len(alphabet)+1)
	for i, symbol := range append([]string{""}, strings.Split(alphabet, "")...) {
		indices[i] = -1
		for j, character := range charset {
			if character == symbol {
				indices[i] = j
				break
			}
		}
		if indices[i] < 0 {
			return nil, fmt.Errorf("captcha charset has no symbol %q", symbol)
		}
	}
	runner, err := onnx.Open(ctx, state.Library, filepath.Join(state.Path, "model.onnx"))
	if err != nil {
		return nil, err
	}
	return &ddddocrRecognizer{runner: runner, indices: indices, vocabulary: len(charset)}, nil
}

// Close 释放原生推理会话及引擎。
func (r *ddddocrRecognizer) Close() { r.runner.Close() }

// Recognize 读取 GIF 首帧并从真实输出概率路径解码固定五位小写字母。
func (r *ddddocrRecognizer) Recognize(ctx context.Context, image []byte) (string, error) {
	shape, pixels, err := preprocess(image)
	if err != nil {
		return "", err
	}
	dimensions, logits, err := r.runner.Run(ctx, shape, pixels)
	if err != nil {
		return "", err
	}
	if len(dimensions) != 3 || dimensions[1] != 1 || dimensions[2] != int64(r.vocabulary) || dimensions[0] <= 0 || int64(len(logits)) != dimensions[0]*dimensions[2] {
		return "", fmt.Errorf("unexpected captcha output shape %v with %d values", dimensions, len(logits))
	}
	frames := int(dimensions[0])
	scores := make([][]float64, frames)
	for frame := range frames {
		scores[frame] = make([]float64, len(r.indices))
		for i, index := range r.indices {
			scores[frame][i] = float64(logits[frame*r.vocabulary+index])
		}
	}
	// 同一帧的 log-softmax 归一化项对所有 CTC 路径相同，直接累加 logits 保持最大路径。
	return decode(scores)
}

// preprocess 对齐 Pillow 调色板 GIF 的最近邻缩放及转灰度顺序。
func preprocess(data []byte) ([]int64, []float32, error) {
	if len(data) > maxCaptchaBytes {
		return nil, nil, fmt.Errorf("captcha GIF exceeds %d bytes", maxCaptchaBytes)
	}
	config, err := gif.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, nil, fmt.Errorf("decode captcha GIF dimensions: %w", err)
	}
	if config.Width <= 0 || config.Height <= 0 || int64(config.Width)*int64(config.Height) > maxCaptchaPixels {
		return nil, nil, fmt.Errorf("captcha dimensions %dx%d exceed the source pixel budget", config.Width, config.Height)
	}
	width := int(float64(config.Width) * (float64(inputHeight) / float64(config.Height)))
	if width <= 0 || int64(width)*inputHeight > maxCaptchaPixels {
		return nil, nil, fmt.Errorf("resized captcha dimensions %dx%d exceed the pixel budget", width, inputHeight)
	}
	image, err := gif.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, nil, fmt.Errorf("decode captcha GIF: %w", err)
	}
	bounds := image.Bounds()
	pixels := make([]float32, width*inputHeight)
	for y := range inputHeight {
		sourceY := bounds.Min.Y + int((float64(y)+0.5)*float64(bounds.Dy())/inputHeight)
		for x := range width {
			sourceX := bounds.Min.X + int((float64(x)+0.5)*float64(bounds.Dx())/float64(width))
			red, green, blue, _ := image.At(sourceX, sourceY).RGBA()
			gray := (19595*(red>>8) + 38470*(green>>8) + 7471*(blue>>8) + 32768) >> 16
			pixels[y*width+x] = float32(gray) / 255
		}
	}
	return []int64{1, 1, inputHeight, int64(width)}, pixels, nil
}

// decode 用输出长度与上一帧符号作为状态，回溯五字符的最大 CTC 路径。
func decode(frames [][]float64) (string, error) {
	symbols := len(alphabet) + 1
	states := (answerLength + 1) * symbols
	scores := make([]float64, states)
	for i := range scores {
		scores[i] = math.Inf(-1)
	}
	scores[0] = 0
	predecessors := make([][]int, len(frames))
	emits := make([][]bool, len(frames))
	for frame, probabilities := range frames {
		next := make([]float64, states)
		for i := range next {
			next[i] = math.Inf(-1)
		}
		predecessors[frame] = make([]int, states)
		emits[frame] = make([]bool, states)
		for count := 0; count <= answerLength; count++ {
			offset := count * symbols
			best := 0
			for previous := 1; previous < symbols; previous++ {
				if scores[offset+previous] > scores[offset+best] {
					best = previous
				}
			}
			next[offset] = scores[offset+best] + probabilities[0]
			predecessors[frame][offset] = offset + best
			if count == 0 {
				continue
			}
			for symbol := 1; symbol < symbols; symbol++ {
				state := offset + symbol
				previous := state
				extend := false
				for alternative := range symbols {
					candidate := (count-1)*symbols + alternative
					if alternative != symbol && scores[candidate] > scores[previous] {
						previous = candidate
						extend = true
					}
				}
				next[state] = scores[previous] + probabilities[symbol]
				predecessors[frame][state] = previous
				emits[frame][state] = extend
			}
		}
		scores = next
	}
	last := answerLength * symbols
	for state := last + 1; state < states; state++ {
		if scores[state] > scores[last] {
			last = state
		}
	}
	if math.IsInf(scores[last], -1) || math.IsNaN(scores[last]) {
		return "", fmt.Errorf("no finite CTC path with output length %d", answerLength)
	}
	output := make([]byte, 0, answerLength)
	for frame := len(frames) - 1; frame >= 0; frame-- {
		if emits[frame][last] {
			output = append(output, alphabet[last%symbols-1])
		}
		last = predecessors[frame][last]
	}
	for i, j := 0, len(output)-1; i < j; i, j = i+1, j-1 {
		output[i], output[j] = output[j], output[i]
	}
	return string(output), nil
}
