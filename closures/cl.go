package main

import "fmt"

// closures are nothing but used to write anonymous functions.
//closures are a function that remembers vars from the palce where it was created.
//even ater that place has finished executing.

// anonymous functions are nothing but functions without names

// this is a normal conventional function which has a name  , so this is a normal func
func add(a int, b int) int {
	return a + b
}

//anonynous function :
//it has no name ,
//can be assigned to a var
//can be returned from another function
// func(a , b int) int {
//     return a + b
// }

//anonymous functions are not allowed to stay on the top level as no one will be able to call it
//and it stays like that.

func intSeq() func() int { //function intSeq is a function that take no arguments ,that
	//returns a function that take sno argument and returns an int.
	i := 0
	return func() int { //this anonymous function captures i  , which makes it a closure.
		//what capture i normally means
		//normally when a function returns all local variables are destroyed.
		//obv u can keep global variables but without that we are talking here.
		//so  , here
		//the returned function still needs i
		//so go moves i to heap memory
		//the returned function keeps a reference to it/
		//this is crucial coz i dosent dissappear when func intSeq finishes execution
		i++
		return i
	}

}

func main() {
	nextInt := intSeq() //first call
	//that means calls intSeq , i = 0 , closure function inside that func called , captures it , increments to 1 , returns it.
	//second call
	fmt.Println(nextInt()) //second call ,
	fmt.Println(nextInt()) //third call

	//so why is not reset ?
	//i is not inside main .
	//it belongs to the closure not the function call
	//the function carries the environment

	//creating second independent closures
	nextInts := intSeq()
	fmt.Println(nextInts()) //we call again , that makes it from 0 to 1 now.
	//what happens here is :
	// intSeq() runs again
	//a new i is created at i = 0
	// a new anonymous function is returned.
	//nextInt -> i = 2
	//nextInts -> i = 1
}
