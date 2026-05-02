package commands

import (
	"fmt"
	"os/exec"
	"strings"
)

func TypeOf(command []string) (output string, fatal bool) {
	var builder strings.Builder

	for _, name := range command[1:] {
		_, ok := Handlers[name]
		if ok {
			fmt.Fprintf(&builder, "%s is a shell builtin", name)
		} else if path, err := exec.LookPath(name); err == nil {
			fmt.Fprintf(&builder, "%s is %s", name, path)
		} else {
			fmt.Fprintf(&builder, "%s: not found", name)
		}
		fmt.Fprintf(&builder, "\n")
	}

	return builder.String(), false
}
