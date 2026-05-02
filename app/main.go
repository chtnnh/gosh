package main

import (
	"bufio"
	"fmt"
	"os"

	shlex "github.com/desertbit/go-shlex"

	"github.com/chtnnh/gosh/app/commands"
)

func main() {
	fmt.Printf("$ ")
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		posix := true
		command, err := shlex.Split(scanner.Text(), posix)
		if err != nil {
			// TODO: handle error
			break
		}

		handler, ok := commands.Handlers[command[0]]
		if ok {

			output, fatal := handler(command)
			if fatal {
				break
			}

			fmt.Print(output)

		} else if _, found := commands.Run(command); found {
			// it'll run
		} else {
			fmt.Printf("%s: command not found\n", command[0])
		}
		fmt.Printf("$ ")
	}
}
