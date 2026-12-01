package main

import (
	"fmt"
	"strconv"
)

// var number = 2500

// func tip() {
// 	tip := 300
// 	fmt.Println("Your tip is", tip)
// }

var resturant = "tadias addis"

var (
	fname = "Abebe kebede"
	age   int
)

func main() {

	// fmt.Println("initial print statement in go")
	// fmt.Println(number + number)
	// fmt.Println("Your total is", number)
	// tip()
	// this is first days class exercise
	service := 200
	tip := 25.50
	fmt.Println(service + 90)
	name := "ዶሮ ወጥ"
	fmt.Println(len(name))
	fmt.Println(len([]rune(name)))

	fmt.Println(fname, " ", resturant)
	fmt.Println(age, ":age ")

	total := int(float64(service)+tip) / 100 //assumin it was initialy in santim
	fmt.Println("total: ", total, "ETB")

	//len works for charackers in english but for amharic it counts the bytes
	// use it with rune to find lenght of amharic characters

	wordCk := "Abebe"
	wordck := "አበበ"
	println("eng: ", len(wordCk))
	println("Amh: ", len([]rune(wordck)))

	//strcon  string conversion

	qty,err:=strconv.Atoi("3x")
	if err != nil{
		fmt.Println("Error")
	}else {	fmt.Println(qty)}
    
	text:=strconv.Itoa(56)
	println(text+"Abeba")

	rating,_:=strconv.ParseFloat("4.6",64)
	fmt.Println(rating+5.4)
	fmt.Printf("%T\n",rating)

	//in santim
	subTotal:=50500
    var fee int
	if subTotal <10000{
		fee = 1000
	

	} else if subTotal >=10000 && subTotal<=25000 {
		fee=2000
	} else{
		fee=5000
	}

		fmt.Println(fee)
}
