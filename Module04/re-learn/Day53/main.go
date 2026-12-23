package main

import "fmt"

// func sumSantim(amounts ...int) int {
// 	total := 0
// 	for _, a := range amounts {
// 		total += a
// 	}
// 	return total
// }
var tax=0.15
var discountpers=0.10
func addsTax(amtSantim float64) float64{
	totalSantim:=float64(amtSantim) * tax
	total:=(amtSantim+totalSantim)/100
	return total
}

func discount(amtSantim float64) float64{
	discountSantim:=amtSantim*discountpers
	calcDiscount:=amtSantim-discountSantim
	return calcDiscount
}

func applyAll(p float64,fs ...func(float64) float64) float64{
	for _,f:=range fs{
		p = f(p)
	}
	fmt.Println(p,"ETB")
	return p
}



func main() {
	// fmt.Println(sumSantim(18500, 12000, 24000))
	
	// prices := []int{18500, 12000}
	// fmt.Println(sumSantim(prices...))
	applyAll(1230,addsTax,discount)

}
