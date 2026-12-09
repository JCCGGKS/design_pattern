package decorator

// eino 版装饰者模式：函数式装饰者（functional decorator）。
//
// 对比经典类版（traditional.go）：
//   - 经典版：装饰者是"类"，持有同类型接口引用，靠组合/继承实现
//   - eino 版：装饰者是"函数"，接收一个同类型函数，返回一个包装后的新函数
//
// 本质相同：装饰者与被装饰者同类型、持有引用、调用并增强、可无限嵌套、不修改原对象。
// eino 的 adk/compose 正是用这个结构包装工具调用（WrapInvokableToolCall）和模型调用（WrapModel）。
//
// 本文件各概念的 eino 源码对应（版本基线 eino@v0.9.19）：
//   - Endpoint            → adk/handler.go:34        InvokableToolCallEndpoint
//   - Decorator           → adk/handler.go:193       ChatModelAgentMiddleware.WrapInvokableToolCall
//   - wrap                → compose/tool_node.go:576-592  wrapToolCall
//   - 适配层              → adk/wrappers.go:114-155  handlersToToolMiddlewares
//   - WrapModel 链        → adk/wrappers.go:1039-1056
//   - 真实中间件实现      → adk/middlewares/reduction/reduction.go:426  WrapInvokableToolCall

import (
	"context"
	"fmt"
)

// Endpoint 是被装饰的对象类型：一个函数。
// 对应 eino 的 adk.InvokableToolCallEndpoint（adk/handler.go:34）：
//
//	type InvokableToolCallEndpoint func(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error)
type Endpoint func(ctx context.Context, args string) (string, error)

// Decorator 是装饰者的签名：吃一个 Endpoint，吐一个新的 Endpoint。
// 对应 eino 的 adk.ChatModelAgentMiddleware.WrapInvokableToolCall（adk/handler.go:193）：
//
//	WrapInvokableToolCall(ctx, endpoint InvokableToolCallEndpoint, tCtx *ToolContext) (InvokableToolCallEndpoint, error)
type Decorator func(next Endpoint) Endpoint

// originTool 最内层的"裸调用"。
// 对应 compose/tool_node.go:586-591 里 wrapToolCall 交给 middleware 的核心函数：
//
//	func(ctx context.Context, input *ToolInput) (*ToolOutput, error) {
//	    result, err := it.InvokableRun(ctx, input.Arguments, input.CallOptions...)
//	    return &ToolOutput{Result: result}, nil
//	}
func originTool(ctx context.Context, args string) (string, error) {
	fmt.Printf("  [工具] 执行原始调用，参数=%s\n", args)
	return "result-of-" + args, nil
}

// logDecorator 前置/后置打日志。
// 演示 Wrap* hook 的通用形态：返回的闭包捕获 next，在其前后插逻辑。
// 对应 eino 各中间件的 WrapInvokableToolCall 实现，例如
// adk/middlewares/reduction/reduction.go:426 的 typedToolReductionMiddleware。
func logDecorator(name string) Decorator {
	return func(next Endpoint) Endpoint {
		return func(ctx context.Context, args string) (string, error) {
			fmt.Printf("  [%s] before\n", name)
			result, err := next(ctx, args) // 调用被装饰者
			fmt.Printf("  [%s] after, result=%s\n", name, result)
			return result, err
		}
	}
}

// safeDecorator 把错误转成字符串。
// 对应官方教程 quickstart/chatwitheino/cmd/ch05 的 safeToolMiddleware：
// 用 WrapInvokableToolCall 包裹工具调用，捕获 error 后返回 "[tool error] ..." 字符串，
// 让模型能理解错误并自行纠错。注意中断类错误（compose.IsInterruptRerunError）应继续上抛。
func safeDecorator(next Endpoint) Endpoint {
	return func(ctx context.Context, args string) (string, error) {
		result, err := next(ctx, args)
		if err != nil {
			return fmt.Sprintf("[tool error] %v", err), nil // 装饰：错误转字符串
		}
		return result, nil
	}
}

// retryDecorator 失败重试（简化版，最多一次）。
// 对应 eino 的模型调用重试链路 adk/wrappers.go:1039-1056（WrapModel 包装循环），
// 以及配置 ModelRetryConfig（adk/handler.go 中 TypedModelRetryConfig）。
// 这里简化为工具调用层面的重试，演示同一个装饰结构。
func retryDecorator(next Endpoint) Endpoint {
	return func(ctx context.Context, args string) (string, error) {
		result, err := next(ctx, args)
		if err != nil {
			fmt.Println("  [重试] 第一次失败，再试一次")
			return next(ctx, args)
		}
		return result, nil
	}
}

// wrap 把多个装饰者套成一条链。
// 关键：从后往前遍历，让 decorators[0] 成为最外层——与 eino 的 handlers[0] 约定一致。
//
// eino 源码对应（compose/tool_node.go:576-592）：
//
//	middleware := func(next InvokableToolEndpoint) InvokableToolEndpoint {
//	    for i := len(middlewares) - 1; i >= 0; i-- {
//	        next = middlewares[i](next)
//	    }
//	    return next
//	}
//	return middleware(func(ctx, input) { return it.InvokableRun(...) })
//
// adk 的 Handler 先经 adk/wrappers.go:114-155 的 handlersToToolMiddlewares
// 适配成 compose.ToolMiddleware，才进入上面的 wrapToolCall。
// 模型调用侧的同构包装在 adk/wrappers.go:1039-1056（从后往前调 WrapModel）。
func wrap(core Endpoint, decorators []Decorator) Endpoint {
	next := core
	for i := len(decorators) - 1; i >= 0; i-- {
		next = decorators[i](next)
	}
	return next
}
