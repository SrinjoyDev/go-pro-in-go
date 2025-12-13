package main

import (
	"fmt"
	"maps"
)

//maps are go's one of the built in data types .
//sometimes called hashes or dicts in other languages

func main() {

	//to create an empty map , use the builit in make method
	//make(map[key-type]val-type)
	m := make(map[string]int)

	//set key-value pair using typical := name[key]= value method
	//syntax
	m["k1"] = 6
	m["k2"] = 7

	//printing a map will show all its key value pairs
	fmt.Println("map :", m)

	//get a value for a key with 'name[key]'

	val1 := m["k1"]
	fmt.Println("get val1 : ", val1)

	//if the key dosent exist the [zero value ] of the return type is returned.
	v3 := m["k3"]
	fmt.Println("v3 : ", v3)

	//the built in del deletes the key value pair from the map
	delete(m, "k2")
	fmt.Println("del", m)

	//to remove all we can do clear operation that is also a built in method in go
	clear(m)
	fmt.Println("clear", m)

	// The optional second return value when getting a
	// value from a map indicates if the key was present
	// in the map. This can be used to disambiguate
	// between missing keys and keys with zero values
	// like `0` or `""`. Here we didn't need the value
	// itself, so we ignored it with the _blank identifier_
	// `_`.
	_, prs := m["k2"]
	fmt.Println("prs:", prs)

	// You can also declare and initialize a new map in
	// the same line with this syntax.
	n := map[string]int{"foo": 1, "bar": 2}
	fmt.Println("map:", n)

	n2 := map[string]int{
		"foo": 1,
		"bar": 2,
	}
	if maps.Equal(n, n2) {
		fmt.Println("both maps are equal")
	}

}
