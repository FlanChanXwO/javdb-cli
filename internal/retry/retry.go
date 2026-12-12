// Package retry 提供可取消的重试调度，业务方决定哪些失败允许重试。
package retry

import (
	"context"
	"errors"
	"math/rand/v2"
	"time"
)

// 等待策略使用配置中的名称。
const (
	Fixed       = "fixed"
	Random      = "random"
	Linear      = "linear"
	Exponential = "exponential"
)

// Policy 保存已校验的重试参数。MaxRetries 不含首次尝试。
type Policy struct {
	MaxRetries  int
	Strategy    string
	Interval    time.Duration
	RandomMax   time.Duration
	MaxInterval time.Duration
}

// Delay 计算第 n 次重试前的等待时长，n 从 1 开始。
func (p Policy) Delay(n int) time.Duration {
	switch p.Strategy {
	case Fixed:
		return p.Interval
	case Random:
		return p.Interval + rand.N(p.RandomMax-p.Interval+1)
	case Linear:
		if time.Duration(n) > p.MaxInterval/p.Interval {
			return p.MaxInterval
		}
		return p.Interval * time.Duration(n)
	case Exponential:
		// 先反向移位比较，避免倍增后溢出。
		if p.Interval > p.MaxInterval>>(n-1) {
			return p.MaxInterval
		}
		return p.Interval << (n - 1)
	default:
		panic("unknown retry strategy: " + p.Strategy)
	}
}

// Do 立即执行首次操作，失败后由 retryable 判定是否允许重试。
// before 在等待前收到重试序号及本轮实际延迟，返回错误时保留操作失败原因。
func Do(ctx context.Context, p Policy, operation func() error, retryable func(error) bool, before func(int, time.Duration) error) error {
	for retries := 0; ; retries++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := operation()
		if err == nil || retries == p.MaxRetries || !retryable(err) {
			return err
		}
		if ctx.Err() != nil {
			return errors.Join(err, ctx.Err())
		}
		delay := p.Delay(retries + 1)
		if before != nil {
			if notifyErr := before(retries+1, delay); notifyErr != nil {
				return errors.Join(err, notifyErr)
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
	}
}
