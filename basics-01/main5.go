package main

import (
	"fmt"
)

func calc(x int, y int) (add int, sub int, mul int) {
	add = x + y
	sub = x - y
	mul = x * y
	print("test print")

	return
}

func main() {
	a := 10
	b := 15
	v1, v2, v3 := calc(a, b)
	fmt.Print(v1, v2, v3)
}
