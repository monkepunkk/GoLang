package main

import "fmt"

func main() {

	park := map[string]float64{
		"A4":  200,
		"B8":  400,
		"D32": 960,
		"C12": 1500,
		"A8":  800,
	}
	fmt.Println("места дешевле 500:")
	for name, price := range park {
		if price < 500 {
			fmt.Println(name, price)
		}
	}
	fmt.Println("цены после скидки")
	for name, price := range park {
		if price > 900 {
			park[name] = price * 90 / 100
		}
		fmt.Println(name, park[name])
	}

}
