//for is go lang's only looping construct , here are
//some basic type of for loops

package main

import "fmt"

func main() {

	//the most basic type . with a single condition
	i := 1
	for i <= 3 {
		fmt.Println(i)
		i++
	}

	//a classic intial/condition/after 'for' loops
	for j := 0; j < 3; j++ {
		fmt.Println(j)
	}

	//another way of accomplishing the basic "do this N times"
	//iteration is 'range' over an integer

	for i := range 3 {
		fmt.Println("range", i)
	}

	//'for' without a condition will loop repeatedly until
	//you break out of the loop or 'return' from the enclosing
	//function.

	for {
		fmt.Println("no condtion loop")
		break
	}

	//you can also 'continue' to the next iteration of the loop

	for n := range 6 {
		if n%2 == 0 {
			continue
			//so for even numbers it will go out of the iteration
			//and only will stau in the iteration for odd numbers
		}
		fmt.Println(n) //prints the odd numbers only.
	}

	//important concepts , what range produces

	// 	What range produces
	//-----------------------------------
	// 	Type		||			Returns |
	//------------------------------------
	// array/slice 	=>		index, value |
	// map 			=>		key, value   |
	// string 		=> 		index, rune  |
	// channel 		=> 		value        |
	//------------------------------------

	// You must handle or discard all returned values
	//in go all returned values must be handled which is the go optimisation for not
	//allocating extra memory to unused vars.
	//we will learn and use the '_' which is the blank identifier.
	//who's prime use case is to accept unused values , that is go intentionally ignores , by not allocating memory to that
	//it is just used to satisy go compiler , that okay we are handling all returned values.
}
