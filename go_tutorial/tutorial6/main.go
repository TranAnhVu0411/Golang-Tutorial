package main

import "fmt"

// Struct: can hold mixed type in the form of fields
// which we can defined by name
type gasEngine struct {
	mpg     uint8
	gallons uint8
}

type owner struct {
	name string
}

type gasEngineExpand struct {
	mpg       uint8
	gallons   uint8
	ownerInfo owner // Field can be anything, even a struct
	int
}

// -----------------------------------------------------------------
// Another way to put owner type
//
//	type gasEngineExpand struct {
//		mpg       uint8
//		gallons   uint8
//		owner
//	}
//
// That way, no need to go throw ownerInfo to access name, just access name directly
// var myEngineInitWithOwner gasEngineExpand = gasEngineExpand{5, 1, owner{"Alex"}}
//
//	fmt.Println(myEngineInitWithOwner.mpg, myEngineInitWithOwner.gallons, myEngineInitWithOwner.name)
//
// -----------------------------------------------------------------
// Struct method:
// - Method that directly tied to the struct
// - Have access to the struct instance itself
// (e gasEngine): Assign function to gasEngine type
func (e gasEngine) mileLeft() uint8 {
	return e.gallons * e.mpg
}

// -----------------------------------------------------------------
// Question:
// If we have different type of engine but with somehow same mileLeft function
type electricEngine struct {
	mpkwh uint8
	kwh   uint8
}

func (e electricEngine) mileLeft() uint8 {
	return e.mpkwh * e.kwh
}

// Can we make this function more general (Accept any engine type)
// func canMakeIt(e gasEngine, miles uint8) {
// 	if miles <= e.mileLeft() {
// 		fmt.Println("You can make it there")
// 	} else {
// 		fmt.Println("Need to fuel up first")
// 	}
// }

// => Yes: Interface
type engine interface {
	mileLeft() uint8
}

// object e must have mileLeft method with the signature specified in the interface
func canMakeIt(e engine, miles uint8) {
	if miles <= e.mileLeft() {
		fmt.Println("You can make it there")
	} else {
		fmt.Println("Need to fuel up first")
	}
}

func main() {
	var myEngine gasEngine // default value struct ({mpg: 0, gallons: 0})
	fmt.Println(myEngine.mpg, myEngine.gallons)

	// Shorten way: var myEngineInit gasEngine = gasEngine{25, 15}
	var myEngineInit gasEngine = gasEngine{mpg: 25, gallons: 15}
	fmt.Println(myEngineInit.mpg, myEngineInit.gallons)

	// Set value directly
	myEngineInit.mpg = 20
	myEngineInit.gallons = 10
	fmt.Println(myEngineInit.mpg, myEngineInit.gallons)

	// Access ownerInfo name
	var myEngineInitWithOwner gasEngineExpand = gasEngineExpand{5, 1, owner{"Alex"}, 5}
	fmt.Println(myEngineInitWithOwner.mpg, myEngineInitWithOwner.gallons, myEngineInitWithOwner.ownerInfo.name, myEngineInitWithOwner.int)

	// Anonymous struct - no need to defining name type
	// Define and initialize in the same location
	// (Not reusable)
	var myEngineAnonymous = struct {
		mpg     uint8
		gallons uint8
	}{2, 3}
	fmt.Println(myEngineAnonymous.mpg, myEngineAnonymous.gallons)

	// Call mileLeft method from struct
	fmt.Printf("Total mile left in tank: %v\n", myEngineInit.mileLeft())

	// Apply canMakeIt to gasEngine object and electricEngine object
	var myGasEngine gasEngine = gasEngine{25, 15}
	canMakeIt(myGasEngine, 50)
	var myElectricEngine electricEngine = electricEngine{2, 1}
	canMakeIt(myElectricEngine, 100)
}
