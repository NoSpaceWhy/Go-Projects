package main

import "fmt"

func main() {
	day := []string{"Monday", "Friday", "Sunday"}
	
	for i := 0; i < 3; i++ {
		
		switch day[i]{
			case "Monday":
				fmt.Println("Start")
			case "Friday":
				fmt.Println("Weekend soon")
			default:
				fmt.Println("Normal day")
		}
	}
}
