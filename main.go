package main

import (
	"fmt"
	"math"
)

func main() {
	var weight float64
	fmt.Print("Введіть вашу вагу в кліграмах: ")
	fmt.Scanln(&weight)
	fmt.Printf("Ваша вага %.0f кг\n", weight)

	var growth float64
	fmt.Print("Введіть ваш ріст в метрах: ")
	fmt.Scanln(&growth)
	fmt.Printf("Ваш ріст %.2f м\n", growth)

	var imt = weight / math.Pow(growth, 2)
	fmt.Printf("Ваші ІМТ %.2f\n", imt)

		switch {
	case imt < 16.0:
		fmt.Println("Результат: Дуже великий дефіцит маси тіла")
	case imt >= 16.0 && imt <= 16.9:
		fmt.Println("Результат: Виражений дефіцит маси тіла")
	case imt >= 17.0 && imt <= 18.4:
		fmt.Println("Результат: Недостатня вага")
	case imt >= 18.5 && imt <= 24.9:
		fmt.Println("Результат: Норма")
	case imt >= 25.0 && imt <= 29.9:
		fmt.Println("Результат: Надмірна вага")
	case imt >= 30.0 && imt <= 34.9:
		fmt.Println("Результат: Ожиріння 1-го ступеня")
	case imt >= 35.0 && imt <= 39.9:
		fmt.Println("Результат: Ожиріння 2-го ступеня")
	default: 
		fmt.Println("Результат: Ожиріння 3-го ступеня")
	} 
fmt.Scanln()
}