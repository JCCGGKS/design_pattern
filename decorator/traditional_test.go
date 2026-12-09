package decorator

import (
	"io"
	"os"
	"testing"
)

// captureStdout 捕获函数执行期间的标准输出，用于验证装饰器的调用顺序。
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("创建管道失败: %v", err)
	}
	os.Stdout = w
	fn()
	os.Stdout = oldStdout
	if err := w.Close(); err != nil {
		t.Fatalf("关闭管道写端失败: %v", err)
	}
	data, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("读取管道失败: %v", err)
	}
	if err := r.Close(); err != nil {
		t.Fatalf("关闭管道读端失败: %v", err)
	}
	return string(data)
}

func TestOriginCoffee(t *testing.T) {
	got := captureStdout(t, func() { NewOriginCoffee().makeCoffee() })
	if want := "\n原始咖啡  "; got != want {
		t.Errorf("原始咖啡输出 = %q, 期望 %q", got, want)
	}
}

func TestMilkCoffee(t *testing.T) {
	got := captureStdout(t, func() { NewMilkCoffee(NewOriginCoffee()).makeCoffee() })
	if want := "\n原始咖啡  加牛奶 "; got != want {
		t.Errorf("加牛奶输出 = %q, 期望 %q", got, want)
	}
}

func TestSugarMilkCoffeeChain(t *testing.T) {
	// 链式装饰：原始 → 牛奶 → 糖，顺序应为 原始 → 加牛奶 → 加糖
	got := captureStdout(t, func() {
		NewSugarMilkCoffee(NewMilkCoffee(NewOriginCoffee())).makeCoffee()
	})
	if want := "\n原始咖啡  加牛奶 加糖 "; got != want {
		t.Errorf("链式装饰输出 = %q, 期望 %q", got, want)
	}
}

func TestSugarOnly(t *testing.T) {
	got := captureStdout(t, func() { NewSugarMilkCoffee(NewOriginCoffee()).makeCoffee() })
	if want := "\n原始咖啡  加糖 "; got != want {
		t.Errorf("只加糖输出 = %q, 期望 %q", got, want)
	}
}
