package main

func isPrime(val int) bool {
	if val < 2 {
		return false
	}

	for i := 2; i < 2; i++ {
		if val%i == 0 {
			return false
		}
	}

	return true
}
