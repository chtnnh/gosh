package commands

import (
	"os"
	"os/exec"
)

func Run(command []string) (err error, found bool) {
	name := command[0]
	path, err := exec.LookPath(name)
	if path == "" || err != nil {
		return nil, false
	}

	executable := exec.Command(path, command[1:]...)
	executable.Args[0] = name

	executable.Stderr = os.Stderr
	executable.Stdin = os.Stdin
	executable.Stdout = os.Stdout

	err = executable.Run()
	return err, true
}
