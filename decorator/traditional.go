package decorator

import "fmt"

// 经典 GoF 版装饰者模式：类包类。
// 通过排列组合的方式，在不修改原对象和继承关系的前提下动态增强对象。
// 缺点：派生出的装饰器类会很多。

// 原始功能 - 接口
type Coffee interface {
	makeCoffee()
}

// 原始对象 - 接口实例
type OriginCoffee struct {
}

// 初始化原始对象
func NewOriginCoffee() Coffee {
	return &OriginCoffee{}
}

// 原始对象实现原始功能
func (c *OriginCoffee) makeCoffee() {
	fmt.Printf("\n%s  ", "原始咖啡")
}

// 静态判断原对象是否完全实现原始功能
var _ Coffee = &OriginCoffee{}

// 加一装饰器
type MilkCoffee struct {
	Coffee // 组合式继承
}

func NewMilkCoffee(c Coffee) Coffee {
	return &MilkCoffee{
		Coffee: c,
	}
}

func (c *MilkCoffee) makeCoffee() {
	c.Coffee.makeCoffee()
	fmt.Printf("%s ", "加牛奶")
}

// 加二装饰器
type SugarMilkCoffee struct {
	Coffee // 组合式继承
}

func NewSugarMilkCoffee(c Coffee) Coffee {
	return &SugarMilkCoffee{
		Coffee: c,
	}
}

func (c *SugarMilkCoffee) makeCoffee() {
	c.Coffee.makeCoffee()
	fmt.Printf("%s ", "加糖")
}
