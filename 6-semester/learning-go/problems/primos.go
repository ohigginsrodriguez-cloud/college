package problems

import "fmt"

func isPrime(val int) bool {
	if val < 2 {
		return false
	}

	for i := 2; i < val; i++ {
		if val%i == 0 {
			return false
		}
	}
	return true
}

func TryPrims() {
	fmt.Println("\n=== Prime numbers ===")
	var n int
	fmt.Print("write the n: ")
	if _, err := fmt.Scan(&n); err != nil {
		fmt.Print("Error trying to read the n")
		return
	}

	totalPrimes := 0
	i := 0

	for totalPrimes < n {
		if isPrime(i) {
			totalPrimes++
			fmt.Print(i, " ")
		}
		i++
	}
	fmt.Println()
}
