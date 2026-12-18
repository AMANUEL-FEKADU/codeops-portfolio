package main

import "fmt"

// var resName = "Yod Abyssinia"
// var area = "Bole"

// var (
// 	age    int
// 	price  float64
// 	name   string
// 	active bool
// )
// var subTotal=68500
// var delivery=3000

// var dishes=[]string{"Burger","Sandwich","ጨጨብሳ","ፍርፍር","በያይነቱ"}

const santimPerBirr = 100
func main() {
	// fmt.Printf("Welcome to our %s location of %s", area, resName)

	// fmt.Printf("%v %v %v %q\n", age, price, active, name)

	// newENtry := make(map[string]int)

	// newENtry["amt"] = 3

	// fmt.Print(newENtry)
	//output: map[amt:3]
	//panic: assignment to entry in nil map

	// serviceFee:=float64(subTotal)/float64(100) * float64((5)/float64(100))
	// grandTotal:=serviceFee +float64(delivery/100)+float64(subTotal)/float64(100)

	// fmt.Printf("subtotal: %.2fETB\n",float64(subTotal/100))
	// fmt.Printf("Service Fee: %.2fETB\n",serviceFee)
	// fmt.Printf("Delivery Fee: %.2fETB\n",float64(delivery/100))
	// fmt.Printf("Grand Total: %.2fETB",grandTotal)

	
	// for i ,dish:=range dishes{
	// 	runLen:=len([]rune(dish))
	// 	fit:=runLen<=20
	// 	fmt.Println(" %d %s %d %v",i+1,dish,runLen,fit)
	// }
 

	//luckely the names i choose would fit i think
	//the len only choses the raw bytes rune give u the unicode


	areas := []string{"Bole", "Kazanchis", "Piassa", "Megenagna", "Ayat"}
	subtotals := []int{10000, 30000, 60000}

	fmt.Printf("%-10s %10s %12s %12s\n", "Area", "Subtotal", "Delivery", "GrandTotal")
	for _, area := range areas {
		var baseFee int
		switch area {
		case "Bole":
			baseFee = 3000
		case "Kazanchis":
			baseFee = 3500
		case "Piassa":
			baseFee = 4000
		case "Megenagna":
			baseFee = 4500
		default:
			baseFee = 5000
		}

		for _, subtotal := range subtotals {
			delivery := baseFee
			if subtotal >= 50000 {
				delivery = 0
			}
			grandTotal := subtotal + delivery

			fmt.Printf(
				"%-10s %10.2f %12.2f %12.2f\n",
				area,
				float64(subtotal)/santimPerBirr,
				float64(delivery)/santimPerBirr,
				float64(grandTotal)/santimPerBirr,
			)
		}
	}
}
