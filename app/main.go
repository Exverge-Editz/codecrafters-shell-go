package main

import (
	"fmt"
	"bufio"
	"os"
)

// Ensures gofmt doesn't remove the "fmt" import in stage 1 (feel free to remove this!)
var _ = fmt.Print

func main() {

	reader := bufio.NewReader(os.Stdin)
	
	for {
		fmt.Print("$ ")
		// Captures the user's command in the "command" variable
		command, err := reader.ReadString('\n')
		if err == nil && command != "exit\n" {
			fmt.Println(command[:len(command)-1] + ": command not found")
		} else if err == nil && command == "exit\n" {
			fmt.Println("Exiting...")
			break
		}
	}
}