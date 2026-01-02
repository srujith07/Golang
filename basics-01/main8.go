package main

import (
	"fmt"
	"strconv"
)

func int_to_float(x int) (y float64) {

	y = float64(x)

	return
}

func float_to_int(x float32) (y int) {
	y = int(x)
	return
}

func str_to_int(x string) (int, error) {
	y, er := strconv.Atoi(x)

	if er != nil {
		return 0, er
	} else {
		return y, nil
	}

}

func int_to_str(x int) string {
	y := strconv.Itoa(x)
	return y
}

func main() {
	var choice int
	fmt.Println("what type casting you wanna do")
	fmt.Println("1. Integer to Float")
	fmt.Println("2. Float to Integer")
	fmt.Println("3. String to Float")
	fmt.Println("2. Integer to String")
	fmt.Scanln(&choice)

	switch choice {
	case 1:
		var inp_num int

		fmt.Println("Enter Intger to get Float")
		fmt.Scanln(&inp_num)
		fmt.Println(int_to_float(inp_num) + 0.2)

	case 2:
		var inp_num float32
		fmt.Println("Enter Float to get Integer")
		fmt.Scanln(&inp_num)
		fmt.Println(float_to_int(inp_num))

	case 3:
		var inp_num string
		fmt.Println("Enter String to get Integer")
		fmt.Scanln(&inp_num)
		fmt.Println(str_to_int(inp_num))

	case 4:
		var inp_num int
		fmt.Println("Enter Intger to get String")
		fmt.Scanln(&inp_num)
		fmt.Println(int_to_str(inp_num))
	}
}
