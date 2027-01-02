package problems

import "fmt"

func friends(val int) int {
	total := 0

	for i := 1; i < val; i++ {
		if val%i == 0 {
			total += i
		}
	}

	return total
}

func TryFriends() {
	var fitstNumber int
	var secondNumber int

	fmt.Println("\n\n=== Friend numbers ===")

	fmt.Print("Write the first number: ")
	if _, err := fmt.Scan(&fitstNumber); err != nil {
		fmt.Print("Error trying to read the number")
		return
	}

	fmt.Print("Write the second number: ")
	if _, err := fmt.Scan(&secondNumber); err != nil {
		fmt.Print("Error trying to read the number")
		return
	}

	if friends(fitstNumber) == secondNumber && friends(secondNumber) == fitstNumber {
		fmt.Print("The numbers are friends\n")
		return
	}
	fmt.Print("Not friends\n")
}
