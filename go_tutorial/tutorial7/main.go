package main

import "fmt"

// Pointer: memory location
func main() {
	// Defining pointer (Hold memory address of int32 value)
	// nil in default (hasn't point to anything/doesn't have an address assigned to it)
	var p *int32
	fmt.Printf("The address p hold is: %v\n", p)
	// This code will raise an error (can't get the value at a memory address that doesn't exists)
	// fmt.Printf("The value p points to is: %v\n", *p)

	// p1 store free memory location which is 32 bits wide which p1 use to store a int32 value
	var p1 *int32 = new(int32)
	// Dereferencing pointer (In this case: 0 - default value of int32)
	fmt.Printf("The value p1 points to is: %v\n", *p1)
	// Set new value at the memory location
	*p1 = 10

	// Create pointer from the address of another variable
	var i int32
	var p2 = &i
	fmt.Printf("The address p2 hold is: %v\n", p2)
	fmt.Printf("The value i is: %v\n", i)
	// Change value of p2 => value of i also change
	*p2 = 5
	fmt.Printf("The value i is: %v\n", i)
	// Assign value of k to i => Copy value of k into i memory location
	// var k int32 = 2
	// i = k

	// Exception: Copy slice and update copied slice
	// Both 2 slice are updated
	// Why: slices contain pointers to an underlying array
	var slice = []int32{1, 2, 3}
	var sliceCopy = slice // Copy pointer
	sliceCopy[2] = 4      // Both variable refer to the same data
	fmt.Println(slice)
	fmt.Println(sliceCopy)

	// Pointer and function
	// Address printing is different for thing1 and thing2 => 2 different array
	// thing1 not affected
	var thing1 = [5]float64{1, 2, 3, 4, 5}
	fmt.Printf("\nThe memory location of the thing1 array is: %p", &thing1)
	var result [5]float64 = square(thing1)
	fmt.Printf("\nThe result is: %v", result)
	fmt.Printf("\nThe value of thing1 is: %v", thing1)

	// Update: using pointer instead of value
	// thing1 is updated
	var resultUpdate [5]float64 = squareUpdate(&thing1)
	fmt.Printf("\nThe result is: %v", resultUpdate)
	fmt.Printf("\nThe value of thing1 is: %v\n", thing1)
}

func square(thing2 [5]float64) [5]float64 {
	fmt.Printf("\nThe memory location of the thing2 array is: %p", &thing2)
	for i := range thing2 {
		thing2[i] = thing2[i] * thing2[i]
	}
	return thing2
}

func squareUpdate(thing2 *[5]float64) [5]float64 {
	fmt.Printf("\nThe memory location of the thing2 array is: %p", thing2)
	for i := range thing2 {
		thing2[i] = thing2[i] * thing2[i]
	}
	return *thing2
}
