package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type contactInfo struct {
	Name  string
	Email string
}

type purchaseInfo struct {
	Name   string
	Price  float32
	Amount int
}

// Generic can also be used in struct
type gasEngine struct {
	mpg     uint8
	gallons uint8
}

type electricEngine struct {
	mpkwh uint8
	kwh   uint8
}

type car[T gasEngine | electricEngine] struct {
	carMake  string
	carModel string
	engine   T
}

func main() {
	var intSlice = []int{1, 2, 3}
	// fmt.Printf("Total sum of intSlice is %v\n", sumIntSlice(intSlice))
	fmt.Printf("Total sum of intSlice is %v\n", sumSlice[int](intSlice))

	var float32Slice = []float32{2, 3, 4}
	// fmt.Printf("Total sum of float32Slice is %v\n", sumFloat32Slice(float32Slice))
	fmt.Printf("Total sum of float32Slice is %v\n", sumSlice[float32](float32Slice))
	fmt.Printf("float32Slice is empty %v\n", isEmpty(float32Slice)) // Can omit the type

	// Case when we cannot omit the type
	var contact []contactInfo = loadJSON[contactInfo]("tutorial10/data/contactInfo.json")
	var purchase []purchaseInfo = loadJSON[purchaseInfo]("tutorial10/data/purchaseInfo.json")
	fmt.Printf("Contact info: %+v\n", contact)
	fmt.Printf("Purchase info: %+v\n", purchase)

	// Generic struct
	var gasCar car[gasEngine] = car[gasEngine]{"1122233333", "Toyota", gasEngine{10, 10}}
	var electricCar car[electricEngine] = car[electricEngine]{"3322222111111", "Tesla", electricEngine{20, 20}}
	fmt.Printf(
		"Gas car info: {make: %v, model: %v, mpg: %v, gallon: %v}\n",
		gasCar.carMake, gasCar.carModel, gasCar.engine.mpg, gasCar.engine.gallons,
	)
	fmt.Printf(
		"Electric car info: {make: %v, model: %v, mpkwh: %v, kwh: %v}\n",
		electricCar.carMake, electricCar.carModel, electricCar.engine.mpkwh, electricCar.engine.kwh,
	)
}

// Problem: different input type, same function
func sumIntSlice(slice []int) int {
	var sum int
	for _, value := range slice {
		sum += value
	}
	return sum
}

func sumFloat32Slice(slice []float32) float32 {
	var sum float32
	for _, value := range slice {
		sum += value
	}
	return sum
}

func sumFloat64Slice(slice []float64) float64 {
	var sum float64
	for _, value := range slice {
		sum += value
	}
	return sum
}

// Resolve: using generic
// [T int | float32 | float64]: T only accept int/float32/float64
func sumSlice[T int | float32 | float64](slice []T) T {
	var sum T
	for _, value := range slice {
		sum += value
	}
	return sum
}

// [T any]: accept all type
func isEmpty[T any](slice []T) bool {
	return len(slice) == 0
}

// T can be struct
func loadJSON[T contactInfo | purchaseInfo](filePath string) []T {
	var data, _ = os.ReadFile(filePath)
	var loaded = []T{}
	json.Unmarshal(data, &loaded)
	return loaded
}
