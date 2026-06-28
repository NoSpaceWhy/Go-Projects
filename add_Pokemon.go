// It takes the INput from the user and then it takes the Data and stores it in the struct
package main

import "fmt"

func main(){
	type Pokemon struct {
		Name string
		Level int
	}

	Monster := Pokemon{}

	fmt.Print("Enter Pokemon Name:-")
	fmt.Scanln(&Monster.Name)

	fmt.Print("Enter Pokemon Level:-")
	fmt.Scanln(&Monster.Level)
	
	fmt.Println("\nPokemon Name:-" , Monster.Name)
	fmt.Println("Pokemon Level:-" , Monster.Level)

}
