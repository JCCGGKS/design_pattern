package decorator

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestWrapChainOrder(t *testing.T) {
	var order []string
	// 用三个记录顺序的装饰器验证洋葱模型：A前 → B前 → core → B后 → A后
	a := func(next Endpoint) Endpoint {
		return func(ctx context.Context, args string) (string, error) {
			order = append(order, "A-before")
			result, err := next(ctx, args)
			order = append(order, "A-after")
			return result, err
		}
	}
	b := func(next Endpoint) Endpoint {
		return func(ctx context.Context, args string) (string, error) {
			order = append(order, "B-before")
			result, err := next(ctx, args)
			order = append(order, "B-after")
			return result, err
		}
	}
	core := func(ctx context.Context, args string) (string, error) {
		order = append(order, "core")
		return "ok", nil
	}

	got, err := wrap(core, []Decorator{a, b})(context.Background(), "x")
	if err != nil {
		t.Fatalf("意外错误: %v", err)
	}
	if got != "ok" {
		t.Errorf("结果 = %q, 期望 ok", got)
	}
	want := []string{"A-before", "B-before", "core", "B-after", "A-after"}
	if strings.Join(order, ",") != strings.Join(want, ",") {
		t.Errorf("调用顺序 = %v, 期望 %v", order, want)
	}
}

func TestFirstDecoratorIsOutermost(t *testing.T) {
	// 注册顺序 [first, second]，first 应是最外层（最先 before、最后 after）
	var order []string
	mk := func(name string) Decorator {
		return func(next Endpoint) Endpoint {
			return func(ctx context.Context, args string) (string, error) {
				order = append(order, name+"-before")
				result, err := next(ctx, args)
				order = append(order, name+"-after")
				return result, err
			}
		}
	}
	core := func(ctx context.Context, args string) (string, error) {
		order = append(order, "core")
		return "", nil
	}
	wrap(core, []Decorator{mk("first"), mk("second")})(context.Background(), "")

	want := []string{"first-before", "second-before", "core", "second-after", "first-after"}
	if strings.Join(order, ",") != strings.Join(want, ",") {
		t.Errorf("调用顺序 = %v, 期望 %v", order, want)
	}
}

func TestSafeDecoratorConvertsError(t *testing.T) {
	failing := func(ctx context.Context, args string) (string, error) {
		return "", errors.New("模拟工具失败")
	}
	got, err := wrap(failing, []Decorator{safeDecorator})(context.Background(), "x")
	if err != nil {
		t.Fatalf("safeDecorator 应吞掉 error, 实际: %v", err)
	}
	if got != "[tool error] 模拟工具失败" {
		t.Errorf("结果 = %q, 期望 [tool error] 模拟工具失败", got)
	}
}

func TestRetryDecorator(t *testing.T) {
	calls := 0
	flaky := func(ctx context.Context, args string) (string, error) {
		calls++
		if calls == 1 {
			return "", errors.New("第一次失败")
		}
		return "success", nil
	}
	got, err := wrap(flaky, []Decorator{retryDecorator})(context.Background(), "")
	if err != nil {
		t.Fatalf("意外错误: %v", err)
	}
	if got != "success" || calls != 2 {
		t.Errorf("结果 = %q, 调用次数 = %d, 期望 success/2", got, calls)
	}
}

func TestEinoStyleIntegration(t *testing.T) {
	// 组合三个真实装饰器：日志(最外层) → 错误转换 → 重试(最内层)
	decorators := []Decorator{logDecorator("A"), safeDecorator, retryDecorator}

	// 正常场景
	got, err := wrap(originTool, decorators)(context.Background(), "hello")
	if err != nil || got != "result-of-hello" {
		t.Errorf("正常场景 = (%q, %v), 期望 (result-of-hello, nil)", got, err)
	}

	// 错误场景：重试后仍失败 → safeDecorator 转成字符串
	failing := func(ctx context.Context, args string) (string, error) {
		return "", errors.New("模拟工具失败")
	}
	got, err = wrap(failing, decorators)(context.Background(), "x")
	if err != nil {
		t.Fatalf("错误场景不应抛 error: %v", err)
	}
	if got != "[tool error] 模拟工具失败" {
		t.Errorf("错误场景结果 = %q", got)
	}
}
