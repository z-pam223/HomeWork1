package main

import (
	"fmt"
	"os"
)

func main() {
	var name string
	var age int
	var city string

	fmt.Println("Введите имя")
	fmt.Scanln(&name) // Scanln(&Имя переменной), нужен, чтобы записать туда значения.

	fmt.Println("Введите возраст")
	fmt.Scanln(&age)

	fmt.Println("Введите город")
	fmt.Scanln(&city)

	if name == "" { // || - оператор "или".
		fmt.Println("Ошибка: Введите значение Имя")
		os.Exit(1) //os.Exit - закрытие программы.
	}
	if city == "" {
		fmt.Println("Ошибка: Введите значние Город")
		os.Exit(2)
	}

	fmt.Printf("Привет, %s, Тебе %d лет, ты живешь в %s, это самый лучший город в мире. \n", name, age, city) // Где: %s - строка, %d - число, \n - перевод строки.
}
