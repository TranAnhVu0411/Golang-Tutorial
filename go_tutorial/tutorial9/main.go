package main

import (
	"fmt"
	"time"
)

// Channels:
// High level understanding: A way to enable goroutine to pass around information
// Key feature of channel:
// - Hold data
// - Thread safe (avoid data race when we reading and writing from memory)
// - Listen data (listen when data is added/removed from the channel
// and we can block code execution until one of this event happened)

func main() {
	// ERROR CODE - Comment other and uncomment this to understand the error
	// ---------------------------------------------------------------------
	// // Define a channel only hold a single integer value
	// var c = make(chan int)
	// // Add value 1 to channel
	// c <- 1
	// // Retrieve value from the channel and set that to a variable
	// // This just like pop the value to the channel => channel is now empty
	// var i = <- c
	// fmt.Println(i)
	// ---------------------------------------------------------------------
	// Ran like above => deadlock error
	// Why: c <- 1 => Code will block until something else read from it
	// => unable to reach the next line where we actually read from it
	// => wait forever

	// Fix code
	var c = make(chan int)
	// 1, Start goroutine
	// => the code go to Println statement (Where it waits for the value to be set in the channel)
	go process(c)
	fmt.Println(<-c) // 3, Main function know the value is set => this line is execute
	fmt.Println()

	// New usecase
	// Add values from 0 - 4 to channel using loop
	// => Read the channel multiple times in the main function as well
	// The process will somehow look like this
	// processMultiValues (set 0) -> main Print (pop 0) -> processMultiValues (set 1) -> mainPrint (pop 1) -> ...
	var c1 = make(chan int)
	go processMultiValues(c1)
	// The process need to know how many time it needs to read from the channel => cubersome
	// for i := 0; i <= 4; i++ {
	// 	fmt.Println(<-c1)
	// }
	// Better way: range keyword
	// ---------------------------------------------------------------------
	for i := range c1 {
		fmt.Println(i)
	}
	fmt.Println()
	// ---------------------------------------------------------------------
	// After print all value, the above code is raise deadlock error (*) (if we don't fix the processMultiValues)
	// Why: After going from 0 - 4, the main function will go back to the top of the loop for another value
	// processMultiValues doesn't send any value
	// => wait for new value => deadlock

	// Buffer channel (instead of storing only one value in channel, store multiple value (in this example: 5))
	// Comeback to the story, we will do some task after we print data
	// Process function still active until the main function done
	// (this is bad when the main function also do some super long task => waiting time is long)
	var c2 = make(chan int)
	go processMultiValues(c2)
	for i := range c2 {
		fmt.Println(i)
		time.Sleep(time.Second * 1)
	}
	fmt.Println()
	// No need to make Process function wait => Buffer channel
	var bc = make(chan int, 5)
	// Now all the value is set to the buffer and no need to wait for main function to pop the data from the channel
	// => Process function no need to wait
	go processMultiValues(bc)
	for i := range bc {
		fmt.Println(i)
		time.Sleep(time.Second * 1)
	}
}

func process(c chan int) {
	// 2, Set value to channel and exit the function
	c <- 123
}

func processMultiValues(c chan int) {
	for i := 0; i <= 4; i++ {
		c <- i
	}
	// Add this below code to fix deadlock error mention in (*)
	// Close channel after it complete
	close(c)
	fmt.Println("Exiting process")
}

// Or you can fix error (*) like below
// func processMultiValues(c chan int) {
// 	defer close(c) // Do close channel when function exits
// 	for i := 0; i <= 4; i++ {
// 		c <- i
// 	}
// }
