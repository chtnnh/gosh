package commands

var Handlers map[string]func([]string) (string, bool)

func init() {
	Handlers = map[string]func([]string) (string, bool){
		"cd":   ChangeDir,
		"exit": Exit,
		"echo": Echo,
		"pwd":  Pwd,
		"type": TypeOf,
	}
	_ = Handlers
}
