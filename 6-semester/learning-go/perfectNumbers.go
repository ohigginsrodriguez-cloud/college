package main

func isPerfect(val int) bool {
	total := 0
	for i := 1; i < val; i++ {
		if val%i == 0 {
			total += i
		}
	}
	return val == total
}
