package main

import (
	"fmt"
	"slices"
)

//slices are an important data type in go , giving a more powerful interface to sequences than arrays.

func main() {

	// Unlike arrays, slices are typed only by the
	// elements they contain (not the number of elements).
	// An uninitialized slice equals to nil and has
	// length 0.

	//for java folks  , it is like arrayList.
	var s []string
	fmt.Println("uninit ", s, s == nil, len(s) == 0)

	// To create a slice with non-zero length, use
	// the builtin `make`. Here we make a slice of
	// `string`s of length `3` (initially zero-valued).
	// By default a new slice's capacity is equal to its
	// length; if we know the slice is going to grow ahead
	// of time, it's possible to pass a capacity explicitly
	// as an additional parameter to `make`.

	s = make([]string, 3)
	fmt.Println("emp: ", s, "len: ", len(s), "cap : ", cap(s))

	//we can set and get just like arrays
	s[0] = "a"
	s[1] = "b"
	s[2] = "c"
	fmt.Println("set : ", s)
	fmt.Println("get : ", s[2])

	//len returns the length of the slice as expected
	fmt.Println("len : ", len(s))

	//append in slices where we can add values to end of a slice.
	//note that we need to accept a return value from ascend as it returns a new slice with the new values
	s = append(s, "e")
	s = append(s, "f", "g")
	fmt.Println("appended", s)

	// Slices support a "slice" operator with the syntax
	// `slice[low:high]`. For example, this gets a slice
	// of the elements `s[2]`, `s[3]`, and `s[4]`.

	l := s[2:5]
	fmt.Println("sl1 : ", l)

	//slices upto but exluding s[5]
	l = s[:5]
	fmt.Println("exluding", l)

	//initialise and declare a slice in a single line as well
	t := []string{"g", "h", "i"}
	fmt.Println("dcl ", t)

	//equal method to compare the equality of two slices
	t2 := []string{"j", "k", "o"}
	if slices.Equal(t, t2) {
		fmt.Println("t == t2")
	}
	fmt.Println("t != t2")

	//2d slices just like 2d arrays
	twoD := make([][]int, 3) //we define that , with capaity , at init values are o
	fmt.Println("init 2d slice : ", twoD)
	for i := range 3 {
		innerLen := i + 1
		twoD[i] = make([]int, innerLen) //create the innerlane size as the outside len + 1 size
		for j := range innerLen {
			twoD[i][j] = i + j
		}
	}

	fmt.Println("2d slcie print ", twoD)

}
