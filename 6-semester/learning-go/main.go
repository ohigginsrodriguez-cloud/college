package main

import "fmt"

func main() {
	tryPrims()
	tryPerfects()
}

func tryPrims() {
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

func tryPerfects() {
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
