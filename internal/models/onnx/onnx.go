//go:build (darwin || linux || windows) && (amd64 || arm64)

// Package onnx 通过原生 ONNX Runtime 执行模型，生产运行无需 Python。
package onnx

import (
	"context"
	"fmt"
	"runtime"

	ort "github.com/getcharzp/onnxruntime_purego"
)

// 上游 v1.23.0 的 NewTensor 使用包级 defaultEngine；会话生命周期内独占引擎，
// 避免另一个模型替换全局引擎后创建属于错误引擎的张量。
var engineGate = make(chan struct{}, 1)

// Runner 持有一次模型会话；调用方必须 Close 归还引擎。
type Runner struct {
	engine  *ort.Engine
	session *ort.Session
}

// Open 加载明确路径的运行库与模型，使用单个推理线程与实验基准对齐。
func Open(ctx context.Context, library, model string) (*Runner, error) {
	select {
	case engineGate <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	r := &Runner{}
	ok := false
	defer func() {
		if !ok {
			r.Close()
		}
	}()
	var err error
	r.engine, err = ort.NewEngine(library)
	if err != nil {
		return nil, fmt.Errorf("load ONNX runtime: %w", err)
	}
	options, err := r.engine.NewSessionOptions()
	if err != nil {
		return nil, err
	}
	defer options.Destroy()
	if err := options.SetIntraOpNumThreads(1); err != nil {
		return nil, err
	}
	r.session, err = r.engine.NewSession(model, options)
	if err != nil {
		return nil, fmt.Errorf("load ONNX model: %w", err)
	}
	if len(r.session.InputNames) != 1 || len(r.session.OutputNames) != 1 {
		return nil, fmt.Errorf("expected one model input and output, got %d and %d", len(r.session.InputNames), len(r.session.OutputNames))
	}
	ok = true
	return r, nil
}

// Run 在返回前复制原生输出；实际张量维度由运行结果读取。
func (r *Runner) Run(ctx context.Context, shape []int64, data []float32) ([]int64, []float32, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	input, err := ort.NewTensor(shape, data)
	if err != nil {
		return nil, nil, err
	}
	defer input.Destroy()
	outputs, err := r.session.Run(map[string]*ort.Value{r.session.InputNames[0]: input})
	runtime.KeepAlive(data) // ORT 张量借用 Go 缓冲，推理完成前必须保持存活。
	if err != nil {
		return nil, nil, err
	}
	for _, output := range outputs {
		defer output.Destroy()
	}
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	output := outputs[r.session.OutputNames[0]]
	dimensions, err := output.GetShape()
	if err != nil {
		return nil, nil, err
	}
	values, err := ort.GetTensorData[float32](output)
	if err != nil {
		return nil, nil, err
	}
	return dimensions, append([]float32(nil), values...), nil
}

// Close 按张量、会话、引擎顺序结束此次独占使用。
func (r *Runner) Close() {
	if r.session != nil {
		r.session.Destroy()
	}
	if r.engine != nil {
		r.engine.Destroy()
	}
	<-engineGate
}
