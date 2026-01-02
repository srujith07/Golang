package main

import "fmt"

func is_odd(x int) (value bool) {

	switch {
	case x%2 != 0:
		value = true
	default:
		value = false
	}
	return
}

func main() {
	var numb int
	fmt.Print("Enter the value to check ")
	fmt.Scanln(&numb)
	switch {
	case is_odd(numb) == false:
		fmt.Println("The number you entered is even")
	default:
		fmt.Println("The number you entered is odd")

	}

}
