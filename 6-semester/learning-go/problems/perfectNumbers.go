package problems

import "fmt"

func isPerfect(val int) bool {
	total := 0
	for i := 1; i < val; i++ {
		if val%i == 0 {
			total += i
		}
	}
	return val == total
}

func TryPerfects() {
	fmt.Println("\n=== Perfect numbers ===")
	perfectsRequired := 3
	totalPerfects := 0
	i := 1

	for totalPerfects < perfectsRequired {
		if isPerfect(i) {
			fmt.Print(i, " ")
			totalPerfects++
		}
		i++
	}
}
