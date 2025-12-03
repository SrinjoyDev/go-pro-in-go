//go has various value types including strings,
//integers , floats , bollean ..etc.
//some basic examples

package main
import "fmt"

func main() {
	//strings which can be called be added together with '+'>
	fmt.Println("Kode" + "Master" + "AI")

	//integers and floats
	fmt.Println("1+1 = " , 1+1)
	fmt.Println("7.0/3.0 = " , 7.0/3.0)

	//booleans with boolean operators as you'd expect
	fmt.Println(true && false)
	fmt.Println(true || false)
	fmt.Println(!true)

}
