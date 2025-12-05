package main

import "fmt"
import "testinggg/mymath"

func main() {
	// Notes:

	// when u change the value of an index in an array slice, the value of that same initial value also changes in the original array
	// an array slice is directly related to its main array, meaning any change in one beysama3 in the other

	fmt.Println("Please enter the two numbers!!")

	var num1 float64
	var num2 float64
	var operator string

	fmt.Scan(&num1)
	fmt.Scan(&num2)

	fmt.Println("Which operation would you like to do?")

	fmt.Scan(&operator)

	if operator == "+" {
		mymath.Add(num1, num2)
	} else if operator == "-" {
		mymath.Sub(num1, num2)
	} else if operator == "/" {
		mymath.Div(num1, num2)
	} else if operator == "*" {
		mymath.Mult(num1, num2)
	}

}
