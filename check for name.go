// this is a program that checks for name and If you are gay/happy and also uses if statement 
package main

import "fmt"

func main() {

	var name string
	fmt.Print("Enter Your Name:-")
	fmt.Scanln(&name)

	var Gay string
	fmt.Println("Are you Gay/Happy(Old English)", name, "?")
	fmt.Print("Ans (y/n):- ")
	fmt.Scanln(&Gay)
	if Gay == "y"{
		fmt.Println("I will be praying for your Job Application.")
	} else {
		fmt.Println("I will be praying for a change in your heart..")
	}


	fmt.Println("Get a Job", name, "gng")
}
