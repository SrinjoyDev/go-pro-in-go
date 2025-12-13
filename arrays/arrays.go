package main

import "fmt"

func main() {

	var a [5]int //this means creating array of storage capacity 5 ints
	//if value not assigned that means all are 0s/
	fmt.Println("empty arr a : ", a)

	//settitng a value at an index.
	a[4] = 100
	fmt.Println("set ", a)
	//getting an element from an array
	fmt.Println("get ", a[4])

	//built in len returns the length of an array
	fmt.Println("len ", len(a))

	//syntax to declare and init an array in a single line
	b := [5]int{1, 2, 3, 4, 5}
	fmt.Println("dcl ", b)

	//you can also have the compiler count the number of elements of you with ...
	b = [...]int{1, 2, 3, 4, 5}
	fmt.Println("dcl : ", b)

	//if u specify the index with ':' the elements in between will be zeroed
	b = [...]int{100, 3: 400, 500}
	fmt.Println("idx", b)

	//array types are 1D , but u can compose types to build multi-dimenstion data structures
	var twoD [2][3]int
	for i := range 2 {
		for j := range 3 {
			twoD[i][j] = i + j
		}
	}

	fmt.Println("2d arr", twoD)

	//create or init a multi dimentional array like thgis
	twoD = [2][3]int{
		{1, 2, 3},
		{1, 2, 3},
	}
	fmt.Println("2d init ", twoD)

}
