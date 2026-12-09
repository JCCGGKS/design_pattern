package decorator

import (
	"fmt"
	"testing"
)

func TestFunctionalCoffee(t *testing.T) {
	var oriCofee = func(){
		fmt.Printf("%s ","原始咖啡")
	}

	// oriCofee()
	// 糖 原始咖啡 奶
	MilkCoffee1(SugarCoffee1(DoubleCoffee(3)(oriCofee)))()

	// // 加糖
	// SugarCoffee1(oriCofee)()
	// // 加奶
	// MilkCoffee1(oriCofee)()
}


