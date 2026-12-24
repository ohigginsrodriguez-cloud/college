package main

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
