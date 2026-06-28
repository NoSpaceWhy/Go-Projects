package main

import (
	"fmt" 
	"math/rand/v2"
)

func Gen_Rand_array(size, min, max int)[]int{
	arr := make([]int, size)
	for i := range arr {
		arr[i] = rand.IntN(max-min+1) + min
	}
	return arr
}

func main() {
	arr := Gen_Rand_array(10, 1, 100)
	Smallest_num := arr[0]
	fmt.Println("Randomly Generated Array\n------------------\n", arr, "\n \n")
	for i := 0; i < len(arr); i++{
		// fmt.Println("x = ", x[i])
		// fmt.Println("i = ", i)
		num := arr[i]
		if num > Smallest_num{
			fmt.Println(num , "is not the Smallest number")
		} else {
			fmt.Println(num , "is the Smallest number")
			Smallest_num = num
		}
	}
	fmt.Println("\nTherefore " , Smallest_num , "is the Real Smallest Number")
}
