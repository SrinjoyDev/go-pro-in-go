// variadic functions are functions that can accept varialbe number of arguments in that func
package main

import "fmt"

//example , fmt.Println is a common variadic function.

// here is a function that can take arbiratory numbers of arguments as int in that func.
// no fixed limit of arguments for that function
func sum(nums ...int) {

	fmt.Println(nums, " ")
	total := 0
	//within the function , the type of nums is eqv to []int , we can call len(nums),
	//iterate over it with range etc

	//generally for loops in go return two vars , the index , the var ,
	//if we dont kow the index and we want to assign it , then go wouldnt compile
	//so we say go , i am assigning a blank identifier to it , where i can assign and cant read from
	//and i dont care about it.

	//if we keep or not keep dosent matter in this case , but it is generally good to keep.
	for _, num := range nums { //blank identifier is there to basically ignore the index.
		total += num
	}
	fmt.Println("total  :", total)
}

func main() {

	//variadic functions can be called in the usal way
	sum(1, 2)
	sum(1, 2, 3)

	//if u have already have multiple args in a slice
	//apply them to a variadic func using
	//func(slice ...) likke this
	nums := []int{1, 2, 3, 4}
	sum(nums...)
}
