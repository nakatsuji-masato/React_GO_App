package environment

type ConsoleConfig struct {
	API  string
	Main string
}

type Environment struct {
	Name    string
	APHS    string
	Console ConsoleConfig
}

var Env = Environment{
	Name: "",
	APHS: "",
	Console: ConsoleConfig{
		API:  "/__api/",
		Main: "/",
	},
}
