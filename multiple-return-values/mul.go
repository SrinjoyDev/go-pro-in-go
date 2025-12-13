package main

import "fmt"

func userData(userName string) (string, int, string) {
	fmt.Println("username is : ", userName)
	age := 21
	title := "Das"
	return userName, age, title
}

func main() {

	firstName, age, lastName := userData("Srinjoy")
	fmt.Println("firstname : ", firstName, "age : ", age, "lastname ", lastName)

	//if u want a subset of returned values
	//we can use a blank identifier

	_, _, d := userData("shakir") //will get Das , as the first two are blank identifiers.
	fmt.Println(d)
}
