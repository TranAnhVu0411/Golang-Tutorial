package main

import (
	"fmt"
	"strings"
)

func main() {
	var myString = "résumé"
	fmt.Println(myString)
	fmt.Println(len(myString))
	// Index string like array
	var indexed = myString[1]
	fmt.Println(indexed)                     // Number, 195
	fmt.Printf("%v, %T\n", indexed, indexed) // Specifically, uint8
	// Iterate through string (The index is strange (0, 1, 3, 4, 5, 6))
	for i, v := range myString {
		fmt.Println(i, v)
	}

	// Explain corner:
	// Go represent string in UTF-8
	// Originally, we represent string in binary number
	// Early day, using ASCII encoding = 7 bits to represent 128 character
	// Problem, extending character (chinese, emoji, ...) => using more bits
	// Example: UTF-32 - using 32 bits => New problem: waste lot of memory
	// Example: in UTF-32
	// a: 00000000 00000000 00000000 01100001
	// 😊: 00000000 00000001 11110110 00001010
	// 家: 00000000 00000000 01011011 10110110
	// Covert to UTF8 (Handle those prefix 0)
	// a: 01100001
	// 😊: 11110000 10011111 10011000 10001010
	// 家: 11100101 10101110 10110110

	// é has unicode point number of 233
	// Based on UTF-8 conversion
	// Pattern: 110xxxxx 10xxxxxx
	// 233 => 11101001
	// Add padding => 00011101001
	// Add to pattern => 11000011 10101001 (UTF-8 of é)

	// Example explaination
	// String to binary array
	//  r         é                  s         u         m         é
	// [01110010  11000011 10101001  01110011  01110101  01101101  11000011 10101001]
	// len(myString) = 8 => 8 bytes
	// myString[0] => r: 01110010 == 114
	// myString[1] => Only first half of UTF-8 encoding of é: 11000011 == 195 (Not 233)
	// When iterating over string using range keyword => 233 is back
	// (range keyword doing extra work, knowing second character is 2 bytes character and decode correctly to 233
	// => index 2 being skip when iterating)

	// Easier way to deal with iterating and indexing string
	// Cast it to array of rune (instead of dealing with underlying byte array of string like above)
	var myStringRune = []rune("résumé")
	fmt.Println(myStringRune)      // array of UTF-8 unicode point number
	fmt.Println(len(myStringRune)) // 6, which is correct length
	var runeIndexed = myStringRune[1]
	fmt.Println(runeIndexed) // 233
	for i, v := range myStringRune {
		fmt.Println(i, v)
	}

	// Again, String can be concatenate using +
	var strSlice = []string{"h", "e", "l", "l", "o"}
	var catStr = ""
	for i := range strSlice {
		catStr += strSlice[i]
	}
	fmt.Printf("%v\n", catStr)
	// String immutable in Go => cannot modify once it created
	// catStr[0] = 'j' => error
	// inefficient (new string create after each concatenated iteration => 5 new strings created in total)
	// Solution: built-in strings package Builder
	var strBuilder strings.Builder
	for i := range strSlice {
		strBuilder.WriteString(strSlice[i])
	}
	var catStr1 = strBuilder.String()
	fmt.Printf("%v\n", catStr1)
	// array is allocated internally
	// => value are appended when calling the right string method
	// => Result: new string created from the appended values

}
