package main

import "fmt"

type Film struct {
	name     string
	year     int
	director string
	inCinema bool
	rating   float64
}

func main() {

	film1 := Film{
		name:     "Интерстеллар",
		year:     2014,
		director: "Кристофер Нолан",
		inCinema: false,
		rating:   8.7,
	}

	film2 := Film{
		name:     "Начало",
		year:     2010,
		director: "Кристофер Нолан",
		inCinema: true,
		rating:   8.8,
	}

	film3 := Film{
		name:     "",
		year:     2024,
		director: "Дени Вильнёв",
		inCinema: false,
		rating:   8.5,
	}

	/*fmt.Println(film1)
	fmt.Println(film2)
	fmt.Println(film3)
	fmt.Println("старый рейтинг дюны:", film3.rating)
	film3.rating = 8.1
	fmt.Println("новый рейтинг дюны:", film3.rating)*/
	fmt.Println("asdad")
	if film2.NameCheck() {
		println("имя верное")
	} else {
		fmt.Println("имя пустое")
	}

	if film3.NameCheck() {
		println("имя верное")
	} else {
		fmt.Println("имя пустое")
	}

	if film1.NameCheck() {
		println("имя верное")
	} else {
		fmt.Println("имя пустое")
	}
}
func (f Film) NameCheck() bool {
	if f.name == "" {
		return false
	}
	return true

}
