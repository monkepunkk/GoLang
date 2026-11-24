package main

import "fmt"

func main() {
	litrs := 2

	if litrs < 1 || litrs > 3 {
		fmt.Println("ты еблан")
	} else {
		fmt.Println("нормал")
	}
}
