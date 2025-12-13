package main

import "fmt"

func main() {
	var num = 10
	if num&2 == 0 {
		fmt.Println("num is even")
	} else {
		fmt.Println("num is odd")
	}

	var num2 = 6
	var num3 = 7
	if num2%2 == 0 || num3%2 == 0 {
		fmt.Println("either num2 or num3 is even!!")
	}

	//there is one more pattern of doing if else that is the statement , condition method
	//it is more like
	//if <statement> ; <condition> {}
	//so that statement will be available in the entire if or if-else block.
	//and cant be used outside it.

	if num4 := 9; num4 < 0 {
		fmt.Println("num4 is negative")
	} else if num4 < 10 {
		fmt.Println("num4 is single digit")
	} else {
		fmt.Println("it has multiple digits")
	}
}
