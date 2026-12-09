package decorator

import "fmt"

// 函数式装饰者模式

// 原始功能
type makeCoffee func()

// 装饰器
type DecoratorCoffee func(mcf makeCoffee) makeCoffee

// 通过闭包捕获原始装饰器
func MilkCoffee1(mcf makeCoffee) makeCoffee {
	return func() {
		// 前置动作
		mcf()
		// 后置动作
		fmt.Printf("%s ", "牛奶")
	}
}

// 通过闭包捕获原始装饰器

func SugarCoffee1(mcf makeCoffee) makeCoffee {
	return func() {
		// 前置动作
		fmt.Printf("%s ", "糖")
		mcf()
		// 后置动作
	}
}


func DoubleCoffee (n int) DecoratorCoffee{
	return func(mcf makeCoffee)makeCoffee{
		return func(){
			fmt.Printf("咖啡浓度: %d ", n)
			mcf()
		}
	}
}