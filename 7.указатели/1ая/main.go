package main

import "fmt"

func main() {

	number := 25
	name := "alesha"
	danet := true
	bignumber := -100
	// обычные указатели
	intPtr := &number
	stringPtr := &name
	boolPtr := &danet
	floatPtr := &bignumber
	x := 10
	// нулевые указатели
	var nilIntPtr *int
	secondint := &x

	fmt.Println("Адреса в памяти:")
	fmt.Println(intPtr)
	fmt.Println(stringPtr)
	fmt.Println(boolPtr)
	fmt.Println(floatPtr)

	fmt.Println("их значения:")
	fmt.Println(*intPtr)
	fmt.Println(*stringPtr)
	fmt.Println(*boolPtr)
	fmt.Println(*floatPtr)

	check(nilIntPtr)
	check(secondint)

}

func check(ptr *int) {
	if ptr == nil {
		fmt.Println("пустой")
		return
	}
	fmt.Println("значение:", *ptr)
}
