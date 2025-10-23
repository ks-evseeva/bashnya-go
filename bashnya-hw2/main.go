package main

import "fmt"

func main() {

	var num int
	fmt.Print("Введите ваше число: ")
	fmt.Scan(&num)

	for num >= 12307 {
		fmt.Println("Ошибка: число должно быть меньше 12307")
		fmt.Print("Введите ваше число: ")
		fmt.Scan(&num)
	}

	for num < 12307 {

		if num < 0 {
			num *= -1
		} else if num%7 == 0 {
			num *= 39
		} else if num%9 == 0 {
			num = num*13 + 1
			continue
		} else {
			num = (num + 2) * 3
		}

		if num%13 == 0 && num%9 == 0 {
			break
		} else {
			num += 1
		}
	}

	if num%13 == 0 && num%9 == 0 {
		fmt.Println("service error")
	} else {
		fmt.Printf("Ваше новое число: %v\n", num)
	}
}
