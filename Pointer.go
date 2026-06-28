package main

import "fmt"

func main(){
	x := 10 // var
	fmt.Println(&x) // address
	p := &x // Pointer
	fmt.Println(*p) // Value Through Pointer
}
