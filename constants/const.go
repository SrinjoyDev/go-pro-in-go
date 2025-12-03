//go supports constants of chat , string , boolean
//and numeric valies

package main

import (
	"fmt"
	"math"
)

//declare constant s 
const s string = "Constant";

func main() {
	//access the constant inside the main function
	fmt.Println(s);

	//a const statement can also appear inside the function body
	const DAILY_LEARNERS = 100000;

	//constants expressions perform arithmetic with 
	//arbiratory precision
	const d = 3e20/DAILY_LEARNERS;
	fmt.Println(d);

	// a numeric constant has no type untile its given 
	//one such as by an explicit conersion.
	fmt.Println(int64(d));

	//a number can be given a type by using it in a 
	//context that requires one , such as varialble assignment
	//or function call , For example . here math.Sin expects
	//a float64.

	//math.Sin is used to calc the sin of a given angle
	//yes the sin theta thing.

	fmt.Println(math.Sin(DAILY_LEARNERS));
}

