package main

import (
	"fmt"
	"study/packtest"
)

func main() {

	house2 := packtest.NewHouse("", 4, 7, 1000)
	if house2.Validate() {
		fmt.Println("все верно")
	}
	fmt.Println(house2)
}
