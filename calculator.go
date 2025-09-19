package main

import (
	"fmt"
)

type CalculatorStory struct {
	values []float64
	result float64
}

func main() {

	fmt.Println("Это калькулятор. Необходимо вводить 2 значения.\nКоманды: сложение - Sum, вычитание - Sub, умножение - Mul, деление - Div, для просмотра истории введите Story, для выхода введите Exit")

	var comand string

	sliceStory := make([]CalculatorStory, 0)

	for comand != "Exit" && comand != "exit" {
		fmt.Scanln(&comand)

		switch comand {
		case "Sum", "sum":
			fmt.Println("Введите числа для суммы")
			var a, b float64
			fmt.Scan(&a, &b)
			fmt.Println(Sum(a, b))
			sliceStory = append(sliceStory, CalculatorStory{values: []float64{a, b}, result: Sum(a, b)})
			comand = ""
		case "Sub", "sub":
			fmt.Println("Введите числа для вычитания")
			var a, b float64
			fmt.Scan(&a, &b)
			fmt.Println(Sub(a, b))
			sliceStory = append(sliceStory, CalculatorStory{values: []float64{a, b}, result: Sub(a, b)})
			comand = ""
		case "Mul", "mul":
			fmt.Println("Введите числа для умножения")
			var a, b float64
			fmt.Scan(&a, &b)
			fmt.Println(Mul(a, b))
			sliceStory = append(sliceStory, CalculatorStory{values: []float64{a, b}, result: Mul(a, b)})
			comand = ""
		case "Div", "div":
			fmt.Println("Введите числа для деления")
			var a, b float64
			fmt.Scan(&a, &b)
			fmt.Println(Div(a, b))
			sliceStory = append(sliceStory, CalculatorStory{values: []float64{a, b}, result: Div(a, b)})
			comand = ""
		case "Story", "story":
			if len(sliceStory) == 0 {
				fmt.Println("История пуста")
				comand = ""
				continue
			}

			fmt.Println("История операций:")
			for _, value := range sliceStory {
				fmt.Println(value.values, "=", value.result)
			}
		}
	}
}

func Sum(a, b float64) float64 {
	return a + b
}

func Sub(a, b float64) float64 {
	return a - b
}

func Mul(a, b float64) float64 {
	return a * b
}
func Div(a, b float64) float64 {

	if b == 0 {
		return 0
	}

	return a / b
}
