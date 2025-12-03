//in go varialbles are explicitly decalred and used by the
//compiler to eg : check type correctness of function calls

package main
import "fmt"

func main() {

	//var declares 1 or more varialbles
	var a = 1
	var s = "kodemaster ai"
	fmt.Println(a)
	fmt.Println(s)

	var b , c int = 1,2
	var d = b + c 
	fmt.Println(d)

	//go will infer the type of initialized variables:
	var e  = true
	fmt.Println(e)

	//variables declared without a corresponding
	//intialisations are zero-valued for example:
	//zero value for an int is 0
	var f  int 
	fmt.Println(f)

	//the := syntax is shortcut for declaring and 
	//initing a varialble. , eg for
	//var f string = "kodemaster golang course"
	//this syntax is only available inside functions
	g  := "golang course by kodemaster ai"
	fmt.Println(g)
}
