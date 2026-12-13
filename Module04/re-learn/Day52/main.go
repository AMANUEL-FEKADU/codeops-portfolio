package main

import (
	"fmt"
	
)
type Status int


//iota
const (
	placed Status=iota
	accepted
	onTheWay
	delivered
)
func main(){
	fmt.Println("Abebe")

	fmt.Println(placed)
	num :=float64(450)
	fmt.Printf("%T",num)

	dish:="Doro wot";
	di:="ዶሮ ወጥ";

	fmt.Println(len(dish))
	fmt.Println(len(di))
	fmt.Println(len([]rune(di)))
}