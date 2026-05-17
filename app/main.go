package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var _ = fmt.Print

var builtin_m map[string]bool = map[string]bool{
	"type": true,
	"echo": true,
	"exit": true,
}

func main() {

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("$ ")

		command, err := reader.ReadString('\n')

		if err == nil {
			if command == "exit\n" {
				break
			} else if strings.HasPrefix(command, "echo ") {
				fmt.Println(command[5 : len(command)-1])
			} else if strings.HasPrefix(command, "type ") {
				if builtin_m[command[5:len(command)-1]] == true {
					fmt.Println(command[5:len(command)-1] + " is a shell builtin")
				} else {
					path := os.Getenv("PATH")
					paths := filepath.SplitList(path)
					found := false
					for _, p := range paths {
						info, err := os.Stat(filepath.Join(p, command[5:len(command)-1]))
						if err == nil {
							if info.Mode().Perm()&0111 != 0 {
								fmt.Println(command[5:len(command)-1] + " is " + filepath.Join(p, command[5:len(command)-1]))
								found = true
								break
							}
						}
					}
					if !found {
						fmt.Println(command[5:len(command)-1] + ": not found")
					}
				}
			} else {
				fmt.Println(command[:len(command)-1] + ": command not found")
			}
		}
	}
}
