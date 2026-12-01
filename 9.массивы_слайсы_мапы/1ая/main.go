package main

import "fmt"

func main() {

	numbers := [5]int{10, 20, 30, 40, 50}

	prices := [4]float64{100.5, 200.5, 300.5, 400.5}

	statuses := [3]bool{true, false, true}

	index := 2
	fmt.Println(numbers[index]) // вывод по индексу
	fmt.Println(numbers[0])
	fmt.Println(prices[2])

	fmt.Println(numbers) // вывод всего массива

	fmt.Println(len(numbers)) // вывод длинны массива

	for i := 0; i < len(numbers); i++ {
		fmt.Println(numbers[i]) // использовние массива и цикла

	}

	numbers := []int{1, 2, 3, 5, 6, 7, 12}
	names := []string{"lexa", "lepexa", "jopa"}
	numbers2 := make([]int, 0, 5) // длинна - 0, вместимость - 5
	numbers3 := make([]int, 4)    //  автоматическое заполнение 4ех значений, нулевые значение по умолчанию

	names = append(names, "oleg", "makson") // добвил сразу 2 элемента в слайс

	fmt.Println(numbers)
	fmt.Println(names)
}
