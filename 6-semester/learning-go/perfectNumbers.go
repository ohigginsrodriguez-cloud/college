package main

func isPerfect(val int) bool {
	total := 0
	for i int := 1; i < val; i++ {
		if val % i == 0 {
			total += i
		}
	}

	if val == total {
		return true
	}
}

