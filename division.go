package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	var (
		readline = bufio.NewReader(os.Stdin)
		number1  float32
		number2  float32
	)

	fmt.Println("Welcome to simple program calculator (specific in division operator)")

	number1 = float32(getNumber1(readline))
	number2 = float32(getNumber2(readline))

	result(number1, number2)
	fmt.Println("Thank you for using my program!")

}

func getNumber1(reader *bufio.Reader) (number1 int) {
	defer statusApp(false, "Success getting first number.")
	for {
		fmt.Print("\nInsert first number: ")
		val, err := reader.ReadString('\n')
		val = strings.TrimSpace(val)

		number1, err = strconv.Atoi(val)
		if err != nil {
			fmt.Println("Please insert valid number (example 21)")
			continue
		}

		break
	}

	return
}

func getNumber2(reader *bufio.Reader) (number1 int) {
	defer statusApp(false, "Success getting second number.")
	for {
		fmt.Print("\nInsert second number: ")
		val, err := reader.ReadString('\n')
		val = strings.TrimSpace(val)

		number1, err = strconv.Atoi(val)
		if err != nil {
			fmt.Println("Please insert valid number (example 23)")
			continue
		}

		break
	}

	return
}

func result(number1 float32, number2 float32) {
	if number2 == 0 {
		statusApp(true, "Can't divide number with zero.")
	} else {
		fmt.Printf("Result %0.2f / %0.2f = %0.2f\n", number1, number2, number1/number2)
	}

}

func statusApp(err bool, description string) {
	defer endApp()
	if err {
		panic(description)
	}
	fmt.Print(description)
}

func endApp() {
	message := recover()

	if message != nil {
		fmt.Print("\nProgram error with message: ", message)
	}

	fmt.Println("\nProcess success.")
}
