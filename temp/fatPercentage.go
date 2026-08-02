package main

import (
	"fmt"
	"math"
)

func fatPercentage() {
	var weight float64 = 68
	var growth float64 = 1.71
	var age float64 = 19
	var gender float64 = 1 

	// Розрахунок ІМТ
	var imt = weight / math.Pow(growth, 2)
	fmt.Printf("Ваш ІМТ: %.2f\n", imt)

	// Розрахунок відсотка жиру (формула Deurenberg )
	// %жиру = 1.20 × ІМТ + 0.23 × вік − 10.8 × стать − 5.4
	var fatPercentage = 1.20*imt + 0.23*age - 10.8*gender - 5.4
	fmt.Printf("Відсоток жиру: %.2f%%\n", fatPercentage)

	var fatMass = weight * fatPercentage / 100
	fmt.Printf("Маса жиру: %.2f кг\n", fatMass)

	var FatFree =  weight - fatMass
	fmt.Printf("Безжирова маса (м'язи, кістки, органи, вода) %.2f кг", FatFree)

}


// 2–5%	необхідний мінімум (спортсмени)
// 6–13%	атлетична статура
// 14–17%	гарна фізична форма
// 18–24%	середній рівень
// 25%+	ожиріння