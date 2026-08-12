package main

// Average Score Function
func averager1(data []int) (result float32) {
	var sumData float32
	var totalData float32 = 0

	for _, val := range data {
		sumData += float32(val)
		totalData += 1
	}

	result = sumData / totalData
	return
}

/* Average Score Function (variadic function method)
func averager2(number ...int) (result float32) {
	var sumData float32 = 0
	var totalData float32 = 0

	for _, val := range number {
		sumData += float32(val)
		totalData += 1
	}

	result = sumData / totalData
	return
} */

// func main() {
// 	// Variadic Function Method
// 	// averageResult := averager2(10, 20, 30, 40, 50)
// 	// fmt.Println("The result average score: ", averageResult)

// 	// readline := bufio.NewReader(os.Stdin)
// 	// val, err := readline.ReadString('\n')
// 	// val = strings.TrimSpace(val)
// 	// if err != nil {
// 	// 	fmt.Println("error invalid number")
// 	// } else {
// 	// 	number, _ := strconv.Atoi(val)
// 	// 	fmt.Print(10 / number)
// 	// }

// 	// Averager Score Program
// 	var (
// 		readline    = bufio.NewReader(os.Stdin)
// 		number      int
// 		numberSlice = make([]int, 0)
// 	)

// 	fmt.Println("=== Welcome to Averager Score System ===")
// 	for {
// 		fmt.Print("Insert score here to count average (insert 'C' to close program): ")
// 		val, err := readline.ReadString('\n')
// 		val = strings.TrimSpace(val)

// 		if strings.ToLower(val) == "c" {
// 			break
// 		}

// 		number, err = strconv.Atoi(val)
// 		if err != nil {
// 			fmt.Print("\nInvalid number. Data must be typed number (example 32)\n\n")
// 			continue
// 		}

// 		numberSlice = append(numberSlice, number)
// 	}

// 	if len(numberSlice) < 1 {
// 		fmt.Println("You didn't insert any number. Thank you for using our program!")
// 	} else {
// 		fmt.Printf("The result average score = %0.2f. Thank you for using our program!", averager1(numberSlice))
// 	}
// }
