package testpack

import (
	"fmt"
	"study/packtest"
)

func main() {
	fmt.Println("Hello aboba ")
	fmt.Print("cocojambo ")

	house3 := packtest.NewHouse("pupa2", 25, 4, 25000)
	fmt.Println(house3)
}
