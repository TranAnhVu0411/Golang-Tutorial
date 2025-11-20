package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	// var <variable_name> <data_type>
	// int/int8/int16/int32/int64
	// (the larger number it can store, the greater the memory it takes)
	// uint/uint8/... => unsigned integer
	var intNum int16 = 32767
	// var intNum int16 = 32768 => overflow error
	// intNum = intNum + 1 => no error appear, but when printing => unexpected result
	fmt.Println(intNum)

	// float32/float64 (no float type)
	var floatNum float32 = 12345678.9
	// when print out => not correct answer (1.2345679e+07)
	// Change to float64 => problem solve
	fmt.Println(floatNum)

	// Arithmetic operation
	// - Can't perform operation with mix type (int32 + float32 => not allowed)
	// Solution: casting
	var int32Num int32 = 2
	var float32Num float32 = 10.1
	var result float32 = float32(int32Num) + float32Num
	fmt.Println(result)
	// - Integer division return interger (rounded down)
	var intNum1 int = 6
	var intNum2 int = 4
	fmt.Println(intNum1 / intNum2) // 1
	fmt.Println(intNum1 % intNum2) // 2

	// String type
	// If you use "" and need new line, use \n
	// In case you use ``, no need new line (just enter)
	var myString string = "Hello \nworld"
	fmt.Println(myString)
	// Concatenate string using +: "Hello" + " " + "world"

	// String length (More detail in tutorial 5)
	fmt.Println(len("test")) // Not number of string, but number of byte
	fmt.Println(len("a"))    // Print 1
	fmt.Println(len("ƒ"))    // Print 2
	// Actual way to print string len
	fmt.Println(utf8.RuneCountInString("ƒ"))
	// Rune: another data type in go represent a character
	var myRune rune = 'a'
	fmt.Println(myRune) // Not print character, instead, print integer (97) which represent ASCII decimal

	// Boolean
	var myBoolean bool = true // or false
	fmt.Println(myBoolean)

	// Default value
	// Without value declare for variable
	// - int/float/rune => 0
	// - bool => false
	// - string => ''

	// Define variable without a type
	var myVar = "myVar without type"
	// Drop var keyword => still work
	my := "my without var"
	fmt.Println(myVar)
	fmt.Println(my)

	// Define multiple variable for once
	// (The above mentioned abbreviate definitions can apply to this)
	var myVar1, myVar2 int = 1, 2
	fmt.Println(myVar1, myVar2)

	// constant - Cannot change value once they created
	// Must have value initiate
	// const myConst string => error
	const myConst string = "hello world 1"
	// myConstVal = "hello world 2" => error
	fmt.Println(myConst)
}
