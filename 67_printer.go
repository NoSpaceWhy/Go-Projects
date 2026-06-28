// Program which prints 67 the number of times YOU input
package main

import "fmt"

func main() {
	var Revolution int = 1

	fmt.Println("How Many Times Do you want 67 to be printed?")
	fmt.Print("Ans:-")
	fmt.Scanln(&Revolution)
	
	Six_Seven(Revolution)

}

func Six_Seven(Revolution int){
	for i := 1; i < Revolution + 1; i++{
		fmt.Println("67")
	}
}
