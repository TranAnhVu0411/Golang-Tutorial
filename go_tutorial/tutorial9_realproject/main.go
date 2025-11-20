package main

import (
	"fmt"
	"math/rand"
	"time"
)

var MAX_CHICKEN_PRICE float32 = 5
var MAX_TOFU_PRICE float32 = 3

func main() {
	// Check sale on chicken in 3 websites (checkChickenPrice())
	// Find the sales, send the text message with sendMessage() function notify the sale of chicken
	var chickenChannel = make(chan string) // Channel hold the website we found the sale
	var tofuChannel = make(chan string)
	var websites = []string{"walmart.com", "costco.com", "wholefood.com"}
	for i := range websites {
		go checkChickenPrice(websites[i], chickenChannel)
		go checkTofuPrice(websites[i], tofuChannel)
	}
	sendMessage(chickenChannel, tofuChannel)
}

func checkChickenPrice(website string, chickenChannel chan string) {
	for {
		// Check the website every 1 second
		time.Sleep(time.Second * 1)
		var chickenPrice = rand.Float32() * 20
		// If sale found, set the website to the channel
		// And exit the program
		if chickenPrice <= MAX_CHICKEN_PRICE {
			chickenChannel <- website
			break
		}
	}
}

func checkTofuPrice(website string, tofuChannel chan string) {
	for {
		// Check the website every 1 second
		time.Sleep(time.Second * 1)
		var tofuPrice = rand.Float32() * 20
		// If sale found, set the website to the channel
		// And exit the program
		if tofuPrice <= MAX_TOFU_PRICE {
			tofuChannel <- website
			break
		}
	}
}

func sendMessage(chickenChannel chan string, tofuChannel chan string) {
	select {
	case website := <-chickenChannel:
		fmt.Printf("Message: Found the deal on chicken at %s\n", website)
	case website := <-tofuChannel:
		fmt.Printf("Email: Found the deal on tofu at %s\n", website)
	}
}
