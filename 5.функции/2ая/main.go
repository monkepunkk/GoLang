package main

import (
	"fmt"
	"math"
)

func main() {

	koren(1, -5, 6)

}
func koren(a, b, c float64) {
	D := b*b - 4*a*c

	if D > 0 {
		x1 := (-b + math.Sqrt(D)) / (2 * a)
		x2 := (-b - math.Sqrt(D)) / (2 * a)
		fmt.Println("Первый корень:", x1)
		fmt.Println("Второй корень:", x2)
	} else if D == 0 {
		x := -b / (2 * a)
		fmt.Println(x)
	} else {
		fmt.Println("нет корней")
	}
}
