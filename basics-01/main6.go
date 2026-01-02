package main

import "fmt"

func main() {
	var name string
	var age int
	var sex string

	fmt.Println("Before", "Name : ", name, "age : ", age, "gender : ", sex)

	fmt.Print("Enter name : ")
	fmt.Scanln(&name)

	fmt.Print("Enter age : ")
	fmt.Scanln(&age)

	fmt.Print("Enter Gender : ")
	fmt.Scanln(&sex)

	fmt.Println("After", "Name : ", name, "age : ", age, "gender : ", sex)

}
