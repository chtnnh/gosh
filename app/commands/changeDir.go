package commands

import (
	"fmt"
	"os"
)

func ChangeDir(command []string) (output string, fatal bool) {
	output = ""
	target := command[1]

	// TODO: support - to cd into previous directory
	if len(command) == 1 || command[1] == "~" {
		// TODO: error handling
		target, _ = os.UserHomeDir()
	}

	err := os.Chdir(target)
	if err != nil {
		output = fmt.Sprintf("cd: no such file or directory: %s\n", target)
	}

	return output, false
}
