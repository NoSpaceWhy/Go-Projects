package main

import "fmt"

func main() {
	var Bytes float64
	var base_Bytes float64 = 1024

	fmt.Print("Enter the number of Bytes:-")
	fmt.Scan(&Bytes)

	KB := Bytes/ base_Bytes
	fmt.Println("Number of Kb(Killo Bytes):-", KB)
}
