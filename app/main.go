package main

import (
	"fmt"
	"bufio"
	"os"
	"strings"
)

// Ensures gofmt doesn't remove the "fmt" import in stage 1 (feel free to remove this!)
var _ = fmt.Print

var builtin_m = map[string]bool{
	"type": true,
	"echo": true,
	"exit": true,
}

func main() {

	reader := bufio.NewReader(os.Stdin)
	
	for {
		fmt.Print("$ ")
		// Captures the user's command in the "command" variable
		command, err := reader.ReadString('\n')

		if err == nil {
			if command == "exit\n" {
				break
			}else if strings.HasPrefix(command, "echo ") {
				fmt.Println(command[5 : len(command)-1])
			}else if strings.HasPrefix(command, "type "){
				args := strings.TrimPrefix(command, "type ")
				cmdToCheck := args[:len(args)-1]
				i, ok := builtin_m[command[5:len(command)-1]]
				if i == true{
					fmt.Println(command[5:len(command)-1], `is a shell builtin`)
				}else{
					fmt.Println(command[5:len(command)-1], `: not found`)
				}
			}else {
				fmt.Println(command[:len(command)-1] + ": command not found")
			}
		}
	}
}