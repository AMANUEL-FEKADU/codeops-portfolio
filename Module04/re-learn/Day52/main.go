package main

import (
	"fmt"
	"strconv"
	
)
type Status int


//iota
const (
	placed Status=iota
	accepted
	onTheWay
	delivered
)

var order struct{
	paid bool
	price int
}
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



	//strconv imported
	qty,err:= strconv.Atoi("3")

	if(err != nil){
		fmt.Print(qty)
	}


	//covert to and from text

	order.paid=true;
	order.price=1230;
	
	fmt.Println("____________________________")
	  fmt.Printf("destination: %s \n","Bole")
	  fmt.Printf("the price will be: %d\n",684);
	  fmt.Printf("the price in with tax:%.2f\n",749.83554)
	  fmt.Printf("this is a %q\n","quote")
	  fmt.Printf("order: %v\n",order)
	  fmt.Printf("order: %+v\n",order)
	  fmt.Printf("data type: %T\n\n",order.paid)


	  restName:="Yod Abysnnia"
	  area:="Bole"

	  fmt.Printf("Welcome to the %s location of %s\n",area,restName)

	  age:=30;
	  price:=34.6
	  name:="Bob"
	  isActive:=true;

	  fmt.Printf("%v %v %v %q",age,price,isActive,name)

	  subTotalSantim:=68500
	  serviceFee:=5
	  delivery:=3000

	  totalSantim:=float64(subTotalSantim/100)+float64(serviceFee/100)+float64(3000/100)
	  final:=int(totalSantim)+int(float64(delivery/100))

	  fmt.Printf("the total price is %dETB",final)

	 
}