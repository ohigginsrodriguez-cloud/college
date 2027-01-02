package problems

import "fmt"

func fibonacci(n int) {
	var tmp int
	a := 0
	b := 1

	for range n {
		tmp = a + b
		fmt.Print(a, " ")
		a = b
		b = tmp
	}
	fmt.Println("")
}

func TryFibonacci() {
	fmt.Println("\n=== Fibonacci ===")
	fibonacci(10)
}
