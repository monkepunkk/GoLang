package main

import "fmt"

func main() {
	breast := 1.0
	sizeUP(&breast)
	sizeUP(&breast)
	sizeDN(&breast)
	sizeDN(&breast)
	sizeDN(&breast)
	sizeDN(&breast)
	fmt.Println("сиська:", breast)

}

func sizeUP(b *float64) {
	*b++
}
func sizeDN(b *float64) {
	*b--
}
