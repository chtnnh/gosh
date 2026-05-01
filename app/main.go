package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/chtnnh/gosh/app/commands"
)

func main() {
	commands := map[string]func([]string) (string, error, bool){"exit": commands.Exit, "echo": commands.Echo}
	fmt.Print("$ ")

	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		command := strings.Fields(scanner.Text())
		handler, ok := commands[command[0]]
		if ok {
			output, err, fatal := handler(command)
			if err != nil {
				log.Printf("%v\n", err)
			}
			if fatal {
				break
			}
			fmt.Println(output)
		} else {
			fmt.Printf("%s: command not found\n", command[0])
		}
		fmt.Printf("$ ")
	}
}
