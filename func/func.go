package main

import "fmt"

func add(n1 int, n2 int) int {
	return n1 + n2
}

func plusPlus(a int, b int, c int) int {
	return a + b + c
}
func main() {

	res := add(2, 3)

	fmt.Println("add res", res)

	plusPlusRes := plusPlus(res, 3, 4)
	fmt.Println("++", plusPlusRes)
}
