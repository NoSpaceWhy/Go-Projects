package main
import "fmt"

func main() {
	for i := 1; i <= 100; i++{
		if i % 2 == 0{
			fmt.Printf("%f is Even\n", i)
		}
		if i % 2 != 0{
			fmt.Println(i, "is not Even")
		}
	}
}
