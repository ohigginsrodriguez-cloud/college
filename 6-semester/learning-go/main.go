package main

import "fmt"

func main() {
	var n int
	fmt.Print("write the n: ")
	if _, err := fmt.Scan(&n); err != nil {
		fmt.Print("Error trying to read the n")
		return
	}

	totalPrime := 0
	i := 0

	for totalPrime < n {
		if isPrime(i) {
			fmt.Println(i)
			totalPrime++
		}
		i++
	} // fmt.Println("hello world")
	//
	// esPulpo := true
	//
	// if !esPulpo {
	// 	fmt.Println("get out of here impostor")
	// 	return
	// }
	//
	// fmt.Println("Hola dios pulpo")
	//
	// for i := 0; i < 5; i++ {
	// 	fmt.Printf("Ierarcion: %d\n", i)
	// }
	//
	// array := []string{"uno", "dos", "tres"}
	//
	// for idx, value := range array {
	// 	fmt.Printf("Clave: %d - Valor: %s\n", (idx + 1), value)
	// }
	//
	// // while
	// n := 1
	// for n < 6 {
	// 	fmt.Printf("Segundo bucle, iteracion: %d\n", n)
	// 	n++
	// }
}
