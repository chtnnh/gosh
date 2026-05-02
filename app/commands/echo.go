package commands

import (
	"strings"
)

func Echo(command []string) (output string, fatal bool) {
	var builder strings.Builder

	for _, input := range command[1:] {
		builder.WriteString(input)
		builder.WriteString(" ")
	}

	return builder.String() + "\n", false
}
