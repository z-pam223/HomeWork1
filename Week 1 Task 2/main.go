package main

import "fmt"

func main() {
	const rate float64 = 94.15 //Значение курса.1

	var Euro float64
	fmt.Printf("Введите значение евро: ")
	fmt.Scan(&Euro)

	Rub := Euro * rate
	fmt.Printf("Сумма %g EUR, по курсу %g = %g RUB\n", Euro, rate, Rub)
}
