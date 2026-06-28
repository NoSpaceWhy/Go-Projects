package main

import (
	"fmt"
	"os/exec"
)

func main() {
	cmd := exec.Command("cmd", "/C", "git help")

	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Println("Error:-", err)
		return
	}

	fmt.Println(string(output))
}
