package commands

import "os"

func Pwd(_ []string) (output string, fatal bool) {
	// TODO: error handling
	output, _ = os.Getwd()
	return output + "\n", false
}
