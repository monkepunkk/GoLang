package main

import "fmt"

func main() {
	guest("Алексей", 15)
	guest("Иван", 23)
	guest("Мария", 8)
}

func guest(name string, room int) {
	fmt.Println("Здравствуйте,", name)
	fmt.Println("ваш номер:", room)
}
