package main

import "fmt"

func main() {
	// var <variable_name> [<number of elements in array>]<element_data_type>]
	// No value initiate => default value ([0,0,0])
	var intArr [3]int32 // 4 byte (int) * 3 element = 12 bytes for intArr
	// Indexable (first index is 0)
	fmt.Println(intArr[0])
	fmt.Println(intArr[1:3])
	intArr[0] = 1 // Change value by using index
	fmt.Println(intArr[0])

	// Memory location of each element
	fmt.Println(&intArr[0])
	fmt.Println(&intArr[1])
	fmt.Println(&intArr[2])

	// Initialize array
	var intArrInit [4]int32 = [4]int32{2, 3, 4, 5}
	fmt.Println(intArrInit)
	// Shorthanded way to initialize array
	// var intArrInit = [4]int32{2, 3, 4, 5}
	// intArrInit := [4]int32{2, 3, 4, 5}
	// var intArrInit = [...]int32{2, 3, 4, 5}
	// intArrInit := [...]int32{2, 3, 4, 5}

	// Array slice
	// Wrapper around array (slice is an array with some additional functionality)
	// Allocate with 3 memory
	var intSlice []int32 = []int32{3, 4, 5} // Omit the number of element
	fmt.Println(intSlice)
	fmt.Println(&intSlice[0], &intSlice[1], &intSlice[2])
	fmt.Printf("The length is %v with capacity %v\n", len(intSlice), cap(intSlice)) // len: 3, cap: 3
	// Check if the current array have enough room for 4 element => no
	// New array is made with enough capacity and value are copy there
	intSlice = append(intSlice, 6) // Add new value to the slice
	fmt.Println(intSlice)
	fmt.Println(&intSlice[0], &intSlice[1], &intSlice[2], &intSlice[3])
	fmt.Printf("The length is %v with capacity %v\n", len(intSlice), cap(intSlice)) // len: 4, cap: 6
	// fmt.Println(intSlice[4]) // Cannot access this value => index out of range error
	// Add multiple value to the slice using spread operator
	var intSlice2 []int32 = []int32{7, 8}
	intSlice = append(intSlice, intSlice2...)
	fmt.Println(intSlice)
	// Another way to create slice (make(<data_type>, len, cap)) => Will create default value slice
	var intSlice3 = make([]int32, 4, 9)
	fmt.Println(intSlice3)

	// Map:
	// var <variable_name> map[<key_datatype>]<value_datatype> = make(map[<key_datatype>]<value_datatype>)
	var myMap map[string]uint8 = make(map[string]uint8)
	var myMap1 map[string]uint8 = map[string]uint8{"A": 1, "B": 2, "D": 3, "E": 4}
	fmt.Println(myMap)
	fmt.Println(myMap1)
	fmt.Println(myMap1["A"])
	fmt.Println(myMap1["C"]) // If try to get value of unexisted key => return default value of that value data type
	var value, check = myMap1["C"]
	if check {
		fmt.Printf("Key exists with value %v\n", value)
	} else {
		fmt.Println("Key doesn't exist")
	}
	// Delete value in map (no return value)
	delete(myMap1, "B")
	fmt.Println(myMap1)

	// Iteration
	// For loop
	// Array (2, 3, 4, 5)
	for index, value := range intArrInit {
		fmt.Printf("Array item: index=%v, value=%v\n", index, value)
	}
	// Slice (3, 4, 5, 6, 7, 8)
	for index, value := range intSlice {
		fmt.Printf("Slice item: index=%v, value=%v\n", index, value)
	}
	// Map {"A": 1, "D": 3, "E": 4} (No order preserve)
	for key := range myMap1 {
		fmt.Printf("Map item: key=%v\n", key)
	}
	for key, value := range myMap1 {
		fmt.Printf("Map item: key=%v, value=%v\n", key, value)
	}
	// No while loop in Go, instead, we got this
	var i int = 0
	for i < 10 {
		fmt.Println(i)
		i = i + 1
	}
	// Equivalent to this
	for {
		if i >= 10 {
			break
		}
		fmt.Println(i)
		i = i + 1
	}
	// And this
	for i := 0; i < 10; i++ {
		fmt.Println(i)
	}
}
