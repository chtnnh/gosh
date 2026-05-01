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
	fmt.Printf("$ ")
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		command := strings.Fields(scanner.Text())

		handler, ok := commands.Handlers[command[0]]
		if ok {

			output, err, fatal := handler(command)

			if err != nil {
				log.Printf("%v\n", err)
			}

			if fatal {
				break
			}

			fmt.Println(output)

		} else if _, found := commands.Run(command); found {
			// it'll run
		} else {
			fmt.Printf("%s: command not found\n", command[0])
		}
		fmt.Printf("$ ")
	}
}
