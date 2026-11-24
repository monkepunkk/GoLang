package main

import "fmt"

func main() {

	x := 35
	if x >= 18 {
		fmt.Println("на пиво")
	} else if x <= 12 {
		fmt.Println("ты совсем малой")
	} else {
		fmt.Println("не совсем но малой")
	}

}
