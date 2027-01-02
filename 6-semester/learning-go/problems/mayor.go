package problems

import "fmt"

func mayor(val int) int {
	mayor := 0
	for val != 0 {
		dig := val % 10
		val = val / 10
		if dig > mayor {
			mayor = dig
		}
	}
	return mayor
}

func TryMayor() {
	fmt.Println("\n=== Max digit ===")

	fmt.Println("The max digit in the number is:", mayor(123987))
}
