package main

import (
	"fmt"
	"time"
)

func main() {
	i := 2
	fmt.Println("print", i, "as")
	switch i {
	case 1:
		fmt.Println("one")
	case 2:
		fmt.Println("two")
	case 3:
		fmt.Println("three")
	}

	timeNow := time.Now().Weekday()
	switch timeNow {
	case time.Saturday, time.Sunday:
		fmt.Println("weekends")
	default:
		fmt.Println("weekdays")
	}

	//switch without an expression is an alternative way to use if else
	t := time.Now()
	switch {
	case t.Hour() < 12:
		fmt.Println("morning time")
	case t.Hour() > 12 && t.Hour() < 15:
		fmt.Println("afternoon time")
	case t.Hour() > 15 && t.Hour() < 19:
		fmt.Println("evening time")
	case t.Hour() > 19 && t.Hour() < 20:
		fmt.Println("night time")
	default:
		fmt.Println("midnight time")
	}

	// a type 'switch' compares types instead of values . you
	//can use this to discover the type of an interface value
	// in this example 't' will have the type corresponding to it's clause
	whatAmI := func(i interface{}) {
		switch t := i.(type) {
		case bool:
			fmt.Println("I am a bool")
		case int:
			fmt.Println("I am a integer")
		default:
			fmt.Printf("dont know type %T\n", t)
		}
	}

	whatAmI(2)
	whatAmI("Kodemaster AI")
	whatAmI(true)

}
