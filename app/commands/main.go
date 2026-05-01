package commands

var Handlers map[string]func([]string) (string, error, bool)

func init() {
	Handlers = map[string]func([]string) (string, error, bool){
		"exit": Exit,
		"echo": Echo,
		"type": TypeOf,
	}
	_ = Handlers
}
