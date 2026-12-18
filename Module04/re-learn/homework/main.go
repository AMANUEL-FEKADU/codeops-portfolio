package main

import "fmt"

// var resName = "Yod Abyssinia"
// var area = "Bole"

var (
	age    int
	price  float64
	name   string
	active bool
)

func main() {
	// fmt.Printf("Welcome to our %s location of %s", area, resName)

	fmt.Printf("%v %v %v %q\n", age, price, active, name)

	newENtry := make(map[string]int)

	newENtry["amt"] = 3

	fmt.Print(newENtry)
	//output: map[amt:3]
	//panic: assignment to entry in nil map
}
