package main

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

func main() {
	fmt.Println("\n Генератор паролей")
	for {
		fmt.Println("\n Выберите тип пароля:")
		fmt.Println("1. Буквы")
		fmt.Println("2. Буквы + Цифры")
		fmt.Println("2. Буквы + Цифры + Спец. Символы")

		fmt.Scanln(&pickType)

		switch pickType {
		case 1:
			passType = letters

		case 2:
			passType = lettersNumbers

		case 3:
			passType = lettersNumbersSpecial
		default:
			fmt.Println("Ошибка: неверный тип!")
			return
		}

		for {
			fmt.Println("\n Выберите длину пароля (до 32 симвлов)")
			fmt.Scanln(&lenghtPass)

			if lenghtPass >= 1 && lenghtPass <= 32 {
				break
			}

			fmt.Println(" Ошибка: длина должна быть от 1 до 32!")
		}

		for {
			fmt.Println("\n Введите количество паролей")
			fmt.Scanln(&passCount)
			if passCount >= 0 {
				break
			}
			fmt.Println("Ошибка: введите корректное число!")
		}

		for i := 0; i < passCount; i++ {
			password, err := generation(passType, lenghtPass)
			if err != nil {
				fmt.Println("Ошибка:", err)
				return
			} else {
				fmt.Printf("\n %d) %s\n", i+1, password)
			}

		}
	}
}

func generation(passType string, lenghtPass int) (string, error) {
	password := make([]byte, lenghtPass)

	for i := range password {
		j, err := rand.Int(rand.Reader, big.NewInt(int64(len(passType))))
		if err != nil {
			return "", err
		}
		password[i] = passType[j.Int64()]
	}
	return string(password), nil

}
