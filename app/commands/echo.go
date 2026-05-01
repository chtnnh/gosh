package commands

import (
	"strings"
)

func Echo(command []string) (output string, err error, fatal bool) {
	var builder strings.Builder

	for _, input := range command[1:] {
		builder.WriteString(input)
		builder.WriteString(" ")
	}

	output = builder.String()
	return output, nil, false
}
