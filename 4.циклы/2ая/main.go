package main

import (
	"fmt"
	"math/rand"
)

func main() {
	score := 0

	for {
		println("прыжок")
		if rand.Intn(5) == 1 {
			fmt.Println("проигрыш", score)
			return
		} else {
			score++
		}

	}
}
