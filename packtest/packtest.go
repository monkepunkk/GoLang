package packtest

import "fmt"

type House struct {
	Adress string
	Square float64
	Floor  int
	price  float64
}

func main() {
	house1 := House{
		Adress: "фыв",
		Square: 500,
		Floor:  2,
		price:  1000,
	}

	if house1.Validate() {
		println("все верно")
	}

}
func NewHouse(Adress string, Square float64, Floor int, price float64) House {

	return House{
		Adress: Adress,
		Square: Square,
		Floor:  Floor,
		price:  price,
	}
}

func (H House) Validate() bool {
	a := 0

	if H.Adress == "" {
		fmt.Println("Пустой адресс")
		a++
	}

	if H.Square < 10 {
		fmt.Println("неправильная площадь")
		a++
	}

	if H.Floor < 0 || H.Floor > 100 {
		fmt.Println("неверный этаж")
		a++
	}

	if H.price < 0 {
		fmt.Println("неверная цена")
		a++
	}

	if a == 0 {
		return true
	} else {
		return false
	}

}
