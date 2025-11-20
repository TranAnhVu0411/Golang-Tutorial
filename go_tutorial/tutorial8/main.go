package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

// GoRoutine: launch multiple functions and have them execute concurrently
// -----------------------------------------------------------------------
// Concurrency != Parallel execution
// Concurrency: multiple task in progress at the same time
// - Jumping back and forth from working one task to another if only have a minimum CPU core
// (Concurrency, but not parallel)
// If one job of task is taking too long (loading db),
// => working on other job in other task until the time-taking job is complete
// - Having many CPU core, each CPU handle one task (Both Concurrency and Parallel)

var mutex = sync.Mutex{} // Mutex: control writting to result slice in the way to make it safe in concurrent program
var rwmutex = sync.RWMutex{}
var wg = sync.WaitGroup{} // Just a counter
var dbData = []string{"id1", "id2", "id3", "id4", "id5", "id6"}
var result = []string{}
var resultWithMutex = []string{}
var resultWithMutex2 = []string{}

func main() {
	// Run sequentially
	t0 := time.Now()
	for i := 0; i < len(dbData); i++ {
		dbCall(i)
	}
	fmt.Printf("\nTotal execution time when running sequentially: %v\n", time.Since(t0))

	// If we write like this => nothing happen
	// Why:
	// - Our program spawn those tasks in background
	// - Didn't wait for them to finish
	// - Exit before those tasks were completed
	// for i := 0; i < len(dbData); i++ {
	// 	go dbCall(i)
	// }

	// -----------------------------------------------------------------------
	// (Comment one of 3 code block for better understanding)

	// Run concurrently (Correctly)
	// Wait until those tasks were complete and continue the rest of the code
	// t1 := time.Now()
	// for i := 0; i < len(dbData); i++ {
	// 	wg.Add(1) // Spawn new goroutine => add 1 to waitGroup
	// 	go dbCallWaitGroup(i)
	// }
	// wg.Wait() // Wait the counter to back down to 0 => all the task is complete => finish the rest of the code
	// fmt.Printf("\nTotal execution time when running concurrently: %v\n", time.Since(t1))
	// // The data is missing in result - race condition (Run: go run -race tutorial8/main.go for better understanding)
	// fmt.Println("Result when running concurrently", result)

	// Run concurrently + mutex
	// t2 := time.Now()
	// for i := 0; i < len(dbData); i++ {
	// 	wg.Add(1)
	// 	go dbCallMutex(i)
	// }
	// wg.Wait()
	// fmt.Printf("\nTotal execution time when running concurrently+mutex: %v\n", time.Since(t2))
	// // No race condition appear
	// fmt.Println("Result when running concurrently+mutex", resultWithMutex)

	// Run concurrently + mutex upgrade (RWMutex)
	t3 := time.Now()
	for i := 0; i < len(dbData); i++ {
		wg.Add(1)
		go dbCallMutexUpgrade(i)
	}
	wg.Wait()
	fmt.Printf("\nTotal execution time when running concurrently+mutex upgrade: %v\n", time.Since(t3))
	// No race condition appear
	fmt.Println("Result when running concurrently+mutex upgrade", resultWithMutex)
}

func dbCall(i int) {
	// Mock database called delay
	var delay float32 = rand.Float32() * 2000
	time.Sleep(time.Duration(delay) * time.Millisecond)
	fmt.Printf("The result from the database is %v\n", dbData[i])
}

func dbCallWaitGroup(i int) {
	// much smaller delay to test race condition
	time.Sleep(time.Duration(rand.IntN(10)) * time.Millisecond)
	fmt.Printf("The result from the database is %v\n", dbData[i])
	// Append mock data to result to see what happened when we try to print out the result
	result = append(result, dbData[i])
	wg.Done() // Complete task => minus 1 to waitGroup
}

func dbCallMutex(i int) {
	// much smaller delay to test race condition
	time.Sleep(time.Duration(rand.IntN(10)) * time.Millisecond)
	fmt.Printf("The result from the database is %v\n", dbData[i])
	// Check if Lock is set by another goroutine
	// If it has, it will wait until the lock is released and set the lock itself
	mutex.Lock()
	resultWithMutex = append(resultWithMutex, dbData[i])
	mutex.Unlock() // Lock released
	wg.Done()
}

// Placing Lock and Unlock is important
// If you put like this, still work but destroying concurrency of our database calls
// func dbCallMutex(i int) {
// 	mutex.Lock()
// 	time.Sleep(time.Duration(rand.IntN(10)) * time.Millisecond)
// 	fmt.Printf("The result from the database is %v\n", dbData[i])
// 	resultWithMutex = append(resultWithMutex, dbData[i])
// 	mutex.Unlock()
// 	wg.Done()
// }

// sync.Mutex():
// - If the mutex.Lock() and mutex.Unlock() wrapping resultWithMutex slice
// => blocking all goroutine to access to resultWithMutex slice (read + write)
// If we want to block write but not block read
// => Use sync.RWMutex => Lock() and Unlock() work the same
// Adding RLock() and RUnlock()
// Explain more detail in RWMutex explain pdf
func save(result string) {
	rwmutex.Lock()
	resultWithMutex2 = append(resultWithMutex2, result)
	rwmutex.Unlock()
}

func log() {
	rwmutex.RLock()
	fmt.Printf("\nThe current result are %v\n", resultWithMutex2)
	rwmutex.RUnlock()
}

func dbCallMutexUpgrade(i int) {
	time.Sleep(time.Duration(rand.IntN(10)) * time.Millisecond)
	save(dbData[i])
	log()
	wg.Done()
}
