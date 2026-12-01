package main

import "fmt"

func main() {

	type Dog struct {
		Name   string
		Rate   float64
		Polite bool
	}

	dogs := []Dog{
		{Name: "Rex", Rate: 8, Polite: true},
		{Name: "Max", Rate: 9, Polite: false},
		{Name: "Duck", Rate: 7, Polite: true},
		{Name: "Rock", Rate: 6, Polite: false},
	}
	// вывод до изменения оценки
	for i := 0; i < len(dogs); i++ {
		fmt.Print(" Имя:", dogs[i].Name)
		fmt.Print(" оценка:", dogs[i].Rate)
		fmt.Print(" вежливость:", dogs[i].Polite)
		fmt.Println("")
	}

	for i := 0; i < len(dogs); i++ {

		if dogs[i].Polite {
			dogs[i].Rate++
		}
	}

	fmt.Println("")

	// вывод после изменения
	for i := 0; i < len(dogs); i++ {
		fmt.Print(" Имя:", dogs[i].Name)
		fmt.Print(" оценка:", dogs[i].Rate)
		fmt.Print(" вежливость:", dogs[i].Polite)
		fmt.Println("")
	}

}
