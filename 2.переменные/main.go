package main

import "fmt"

func main() {
	var number1 int
	var text1 string
	var da1 bool
	var float1 float32
	x := 10

	fmt.Println("number1 равен:", number1, "text1 равен:", text1, "da1 равен:", da1, "float1 равен:", float1)
	fmt.Println("x до всех операций=", x)
	x = x + 5
	fmt.Println("x после  операции +5 =", x)

	x += 5
	fmt.Println("x после  операции +=5 = ", x)

	x -= 3
	fmt.Println("x после  операции -=3 = ", x)

	x *= 2
	fmt.Println("x после  операции *2 = ", x)

	x /= 4
	fmt.Println("x после  операции /4 = ", x)

	x %= 4
	fmt.Println("x после  операции %=4  = ", x)
}
