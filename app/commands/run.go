package commands

import (
	"os"
	"os/exec"
)

func Run(command []string) (err error, found bool) {
	path, err := exec.LookPath(command[0])
	if path == "" || err != nil {
		return nil, false
	}

	command[0] = path
	executable := exec.Command(path, command...)

	executable.Stderr = os.Stderr
	executable.Stdin = os.Stdin
	executable.Stdout = os.Stdout

	err = executable.Run()
	return err, true
}
