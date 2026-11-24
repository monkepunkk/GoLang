package main

import "fmt"

func main() {
	defer fmt.Println("Первый defer")

	fmt.Println("первая междуебка")

	defer fmt.Println("Второй defer")

	fmt.Println("вторая междуебка")

	defer fmt.Println("Третий defer")

	fmt.Println("Основной код")

	defer fmt.Println("самый последний defer")
}
