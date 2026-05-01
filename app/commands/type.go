package commands

import (
	"fmt"
	"os/exec"
	"strings"
)

func TypeOf(command []string) (output string, err error, fatal bool) {
	var builder strings.Builder

	for idx, name := range command[1:] {
		_, ok := Handlers[name]
		if ok {
			fmt.Fprintf(&builder, "%s is a shell builtin", name)
		} else if path, err := exec.LookPath(name); err == nil {
			fmt.Fprintf(&builder, "%s is %s", name, path)
		} else {
			fmt.Fprintf(&builder, "%s: not found", name)
		}

		// idx is 1 lower because iteration starts at 1
		if idx+1 != len(command)-1 {
			builder.WriteString("\n")
		}
	}

	return builder.String(), nil, false
}
